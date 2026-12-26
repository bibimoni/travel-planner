package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

var (
	errSourceOff   = errors.New("the source has no key")
	errSourceLimit = errors.New("the call limit of the source is reached")
	errSourceDown  = errors.New("the source failed a moment ago")
)

// LiveSource is what every outside source needs: where it is, how long to wait and how often all replicas may ask.
type LiveSource struct {
	BaseURL          string
	Timeout          time.Duration
	MaxResponseBytes int64
	MaxCalls         int
	CallWindow       time.Duration
}

// liveSource asks one outside source, never more often than its limit.
type liveSource struct {
	name   string
	config LiveSource
	client *http.Client
	calls  service.RateLimiter
}

func newLiveSource(name string, config LiveSource, calls service.RateLimiter) liveSource {
	return liveSource{name: name, config: config, client: &http.Client{Timeout: config.Timeout}, calls: calls}
}

func (s liveSource) get(ctx context.Context, path string, query url.Values, into any) error {
	allowed, err := s.calls.Allow(ctx, "source:"+s.name, s.config.MaxCalls, s.config.CallWindow)
	if err != nil {
		return err
	}
	if !allowed {
		return errSourceLimit
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(s.config.BaseURL, "/")+path+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("create %s request", s.name)
	}
	response, err := s.client.Do(request)
	if err != nil {
		// The client's own error repeats the address, and with it the key.
		var refused *url.Error
		if errors.As(err, &refused) {
			err = refused.Err
		}
		return fmt.Errorf("%s request: %w", s.name, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %s", s.name, response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, s.config.MaxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read %s response: %w", s.name, err)
	}
	if int64(len(body)) > s.config.MaxResponseBytes {
		return fmt.Errorf("%s response exceeds %d bytes", s.name, s.config.MaxResponseBytes)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("decode %s response: %w", s.name, err)
	}
	return nil
}

type TomTomConfig struct {
	LiveSource
	APIKey string
	// Modes maps a way of travelling to TomTom's travelMode.
	Modes map[string]string
}

type tomTom struct {
	liveSource
	config TomTomConfig
}

// NewTomTom asks TomTom's Calculate Route: https://docs.tomtom.com/routing-api/documentation/tomtom-maps/v1/calculate-route
//
// Nothing it answers is cached or stored: clause 11.4 of https://docs.tomtom.com/legal/terms-and-conditions
func NewTomTom(config TomTomConfig, calls service.RateLimiter) service.TrafficSource {
	return &tomTom{liveSource: newLiveSource("tomtom", config.LiveSource, calls), config: config}
}

func (t *tomTom) Covers(mode string) bool { return t.config.Modes[mode] != "" }

func (t *tomTom) Minutes(ctx context.Context, mode string, from, to service.RoadPoint, leave time.Time) (float64, error) {
	if t.config.APIKey == "" {
		return 0, errSourceOff
	}
	var answer struct {
		Routes []struct {
			Summary struct {
				Seconds float64 `json:"travelTimeInSeconds"`
			} `json:"summary"`
		} `json:"routes"`
	}
	position := func(point service.RoadPoint) string { return coordinate(point.Lat) + "," + coordinate(point.Lon) }
	err := t.get(ctx, "/routing/1/calculateRoute/"+position(from)+":"+position(to)+"/json", url.Values{
		"key": {t.config.APIKey}, "traffic": {"true"}, "travelMode": {t.config.Modes[mode]},
		"departAt": {leave.Format(time.RFC3339)}, "routeRepresentation": {"summaryOnly"},
	}, &answer)
	if err != nil {
		return 0, err
	}
	if len(answer.Routes) == 0 || answer.Routes[0].Summary.Seconds <= 0 {
		return 0, errors.New("tomtom answered no travel time")
	}
	return answer.Routes[0].Summary.Seconds / secondsPerMinute, nil
}

func coordinate(degrees float64) string { return strconv.FormatFloat(degrees, 'f', 6, 64) }

type OpenMeteoConfig struct {
	LiveSource
	// CellDegrees rounds every position, so that near places share a forecast and nobody learns which place it is.
	CellDegrees float64
	CacheTTL    time.Duration
	// RetryAfter is how long all replicas leave a failing source alone.
	RetryAfter time.Duration
}

type openMeteo struct {
	liveSource
	config OpenMeteoConfig
	cache  *redis.Client
}

const (
	weatherCachePrefix = "weather:cell:"
	weatherDownKey     = "weather:down"
	// forecastDays are today and tomorrow, all a cảnh báo looks at.
	forecastDays = "2"
)

// NewOpenMeteo asks Open-Meteo's forecast: https://open-meteo.com/en/docs
func NewOpenMeteo(config OpenMeteoConfig, cache *redis.Client, calls service.RateLimiter) service.WeatherSource {
	return &openMeteo{liveSource: newLiveSource("open-meteo", config.LiveSource, calls), config: config, cache: cache}
}

func (o *openMeteo) Hours(ctx context.Context, lat, lon float64) ([]service.WeatherHour, error) {
	cell := func(degrees float64) string {
		return strconv.FormatFloat(math.Round(degrees/o.config.CellDegrees)*o.config.CellDegrees, 'f', 2, 64)
	}
	lat2, lon2 := cell(lat), cell(lon)
	key := weatherCachePrefix + lat2 + "," + lon2
	cached, err := o.cache.MGet(ctx, key, weatherDownKey).Result()
	if err != nil {
		return nil, fmt.Errorf("read cached forecast: %w", err)
	}
	if stored, ok := cached[0].(string); ok {
		var hours []service.WeatherHour
		if err := json.Unmarshal([]byte(stored), &hours); err != nil {
			return nil, fmt.Errorf("decode cached forecast: %w", err)
		}
		return hours, nil
	}
	if cached[1] != nil {
		return nil, errSourceDown
	}
	hours, err := o.ask(ctx, lat2, lon2)
	if err != nil {
		return nil, errors.Join(err, o.cache.Set(ctx, weatherDownKey, "1", o.config.RetryAfter).Err())
	}
	encoded, err := json.Marshal(hours)
	if err != nil {
		return nil, fmt.Errorf("encode forecast: %w", err)
	}
	if err := o.cache.Set(ctx, key, encoded, o.config.CacheTTL).Err(); err != nil {
		return nil, fmt.Errorf("cache forecast: %w", err)
	}
	return hours, nil
}

func (o *openMeteo) ask(ctx context.Context, lat, lon string) ([]service.WeatherHour, error) {
	var answer struct {
		Hourly struct {
			Time        []int64    `json:"time"`
			Rain        []*float64 `json:"precipitation"`
			Probability []*float64 `json:"precipitation_probability"`
			Gusts       []*float64 `json:"wind_gusts_10m"`
			Codes       []*int     `json:"weather_code"`
		} `json:"hourly"`
	}
	err := o.get(ctx, "/v1/forecast", url.Values{
		"latitude": {lat}, "longitude": {lon}, "hourly": {"precipitation,precipitation_probability,wind_gusts_10m,weather_code"},
		"timezone": {service.TripTimeZone}, "timeformat": {"unixtime"}, "forecast_days": {forecastDays},
	}, &answer)
	if err != nil {
		return nil, err
	}
	found := answer.Hourly
	if len(found.Time) == 0 || len(found.Rain) != len(found.Time) || len(found.Probability) != len(found.Time) ||
		len(found.Gusts) != len(found.Time) || len(found.Codes) != len(found.Time) {
		return nil, errors.New("open-meteo answered an incomplete forecast")
	}
	hours := make([]service.WeatherHour, 0, len(found.Time))
	for i, at := range found.Time {
		if found.Rain[i] == nil || found.Probability[i] == nil || found.Gusts[i] == nil || found.Codes[i] == nil {
			return nil, errors.New("open-meteo left out a value of the forecast")
		}
		hours = append(hours, service.WeatherHour{Until: time.Unix(at, 0), RainMM: *found.Rain[i], RainProbability: *found.Probability[i],
			GustKMH: *found.Gusts[i], Code: *found.Codes[i]})
	}
	return hours, nil
}
