package platform_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func source(address string) platform.LiveSource {
	return platform.LiveSource{BaseURL: address, Timeout: 200 * time.Millisecond, MaxResponseBytes: 4096, MaxCalls: 2, CallWindow: time.Minute}
}

func TestTomTomAnswersOrFailsWithoutItsKey(t *testing.T) {
	answer, calls := `{"routes":[{"summary":{"travelTimeInSeconds":900}}]}`, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(answer))
	}))
	defer server.Close()
	limiter := platform.NewMemoryRateLimiter()
	config := platform.TomTomConfig{LiveSource: source(server.URL), APIKey: "secret-key", Modes: map[string]string{"car": "car"}}
	ask := func(config platform.TomTomConfig) (float64, error) {
		return platform.NewTomTom(config, limiter).Minutes(t.Context(), "car", service.RoadPoint{Lat: 21, Lon: 105}, service.RoadPoint{Lat: 22, Lon: 105}, time.Now())
	}

	minutes, err := ask(config)
	require.NoError(t, err)
	assert.InDelta(t, 15, minutes, 1e-9)
	answer = `<h1>Developer Inactive</h1>`
	_, err = ask(config)
	require.ErrorContains(t, err, "decode")
	_, err = ask(config)
	require.ErrorContains(t, err, "limit")
	assert.Equal(t, 2, calls, "over the limit nobody is asked")

	server.Close()
	limiter = platform.NewMemoryRateLimiter()
	_, err = ask(config)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret-key", "an error ends up in the log")
	config.APIKey = ""
	_, err = ask(config)
	assert.ErrorContains(t, err, "no key")
	assert.False(t, platform.NewTomTom(config, limiter).Covers("walk"))
}

func TestOpenMeteoIsAskedOncePerCellAndRefusesHoles(t *testing.T) {
	answer, calls := `{"hourly":{"time":[1766545200],"precipitation":[3.5],"precipitation_probability":[80],"wind_gusts_10m":[20.5],"weather_code":[63]}}`, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(answer))
	}))
	defer server.Close()
	cache := redisClient(t)
	weather := platform.NewOpenMeteo(platform.OpenMeteoConfig{LiveSource: source(server.URL), CellDegrees: 0.1, CacheTTL: time.Minute, RetryAfter: time.Minute},
		cache, platform.NewMemoryRateLimiter())

	for range 2 {
		hours, err := weather.Hours(t.Context(), 21.01, 105.81)
		require.NoError(t, err)
		require.Len(t, hours, 1)
		assert.True(t, hours[0].Until.Equal(time.Unix(1766545200, 0)))
		assert.Equal(t, []any{3.5, 80.0, 20.5, 63}, []any{hours[0].RainMM, hours[0].RainProbability, hours[0].GustKMH, hours[0].Code})
	}
	assert.Equal(t, 1, calls)

	answer = `{"hourly":{"time":[1766545200],"precipitation":[null],"precipitation_probability":[80],"wind_gusts_10m":[20.5],"weather_code":[63]}}`
	for range 2 {
		_, err := weather.Hours(t.Context(), 16.05, 108.2)
		require.Error(t, err, "a missing value is not a dry hour")
	}
	assert.Equal(t, 2, calls, "a failing source is left alone")
	_, err := weather.Hours(t.Context(), 21.01, 105.81)
	assert.NoError(t, err, "what is known stays known")
}
