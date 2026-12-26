package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// WarningService owns the CẢNH BÁO HÀNH TRÌNH, with the traffic, the weather and the holidays they come from.
type WarningService interface {
	// Traffic asks the live source for a chặng once, whichever replica comes first; ok is false when it was asked before.
	// Without an answer the chặng keeps its estimate.
	Traffic(ctx context.Context, planID string, leg LegAhead) (known LegAhead, state string, ok bool)
	// ReleaseTraffic gives the question about a chặng back, for a look that stored nothing.
	ReleaseTraffic(ctx context.Context, planID string, leg LegAhead) error
	// Weather finds the stops outdoors of one day that rain or a storm threatens.
	Weather(ctx context.Context, plan model.Plan, places []Place, required []string, day int, now time.Time) (problems []model.WarningProblem, state string)
	// Holiday finds the public holiday of one day with stops.
	Holiday(plan model.Plan, day int) []model.WarningProblem
	// Untold leaves out what need not be stored; Create does so again, so that several replicas tell it once.
	Untold(ctx context.Context, plan model.Plan, problems []model.WarningProblem, now time.Time) ([]model.WarningProblem, error)
	Create(ctx context.Context, plan model.Plan, problems []model.WarningProblem, now time.Time) (bool, error)
	// Solve takes away the problems of an earlier lịch trình that a look at this one has solved, as solved tells.
	Solve(ctx context.Context, plan model.Plan, solved func(model.WarningProblem) bool) error
	// Open lists what still matters for the lịch trình in force, newest first. Options of an earlier one are left out.
	Open(ctx context.Context, plan model.Plan, now time.Time) ([]model.Warning, error)
	// Unsent lists the cảnh báo to be told that still matter.
	Unsent(ctx context.Context, now time.Time) ([]model.Warning, error)
	Lease(ctx context.Context, warning *model.Warning) (bool, error)
	MarkNotified(ctx context.Context, id string) error
	MarkPosted(ctx context.Context, id string) error
	SaveWatch(ctx context.Context, tripID string, watch model.TripWatch) error
	Watch(ctx context.Context, tripID string) (model.TripWatch, error)
	// Facts are the sun and the holiday of each day that has a stop, by its number.
	Facts(plan model.Plan) map[int]model.DayFacts
}

type WarningConfig struct {
	// Travel holds the place tags and the hourly factors.
	Travel         InstanceDefaults
	OutdoorTag     string
	MaxMinorPerDay int
	// RetellAfter is how long an urgent problem is not told again, however often the lịch trình changes.
	RetellAfter time.Duration
	// LegWindow is how long a chặng counts as asked, longer than anyone looks at it.
	LegWindow     time.Duration
	DeliveryLease time.Duration
	Rain          RainRule
	Storm         StormRule
	Holidays      []Holiday
}

// RainRule needs both in one hour.
type RainRule struct{ Probability, MMPerHour float64 }

// StormRule needs one of the WMO codes or the gusts.
type StormRule struct {
	Codes   []int
	GustKMH float64
}

// Holiday is one public holiday, its days as YYYY-MM-DD.
type Holiday struct{ Name, From, To string }

type warningService struct {
	warnings repository.WarningRepository
	traffic  TrafficSource
	weather  WeatherSource
	limiter  Claims
	config   WarningConfig
}

func NewWarningService(warnings repository.WarningRepository, traffic TrafficSource, weather WeatherSource, limiter Claims, config WarningConfig) WarningService {
	return &warningService{warnings: warnings, traffic: traffic, weather: weather, limiter: limiter, config: config}
}

func (s *warningService) Traffic(ctx context.Context, planID string, leg LegAhead) (LegAhead, string, bool) {
	mode := s.config.Travel.roadMode(leg.Mode)
	if !s.traffic.Covers(mode) {
		return leg, "", false
	}
	first, err := s.limiter.Allow(ctx, legClaim(planID, leg), 1, s.config.LegWindow)
	if err != nil {
		logger.Get(ctx).Warn().Err(err).Msg("claim traffic check")
	}
	if err != nil || !first {
		return leg, "", false
	}
	minutes, err := s.traffic.Minutes(ctx, mode, leg.From, leg.To, leg.Leave)
	if err != nil {
		logger.Get(ctx).Info().Err(err).Msg("live traffic not available, estimate used")
		return leg, model.TrafficEstimate, true
	}
	leg.Minutes, leg.Live = minutes, true
	return leg, model.TrafficLive, true
}

func legClaim(planID string, leg LegAhead) string {
	return fmt.Sprintf("traffic-leg:%s:%d:%d", planID, leg.Day, leg.Item)
}

func (s *warningService) ReleaseTraffic(ctx context.Context, planID string, leg LegAhead) error {
	return s.limiter.Release(ctx, legClaim(planID, leg))
}

func (s *warningService) Weather(ctx context.Context, plan model.Plan, places []Place, required []string, number int, now time.Time) ([]model.WarningProblem, string) {
	state := model.WeatherNotNeeded
	var problems []model.WarningProblem
	for _, stop := range dayNumber(plan, number).Items {
		index := slices.IndexFunc(places, func(place Place) bool { return place.PlaceID == stop.PlaceID })
		if !stop.DepartAt.After(now) || index < 0 || !s.config.Travel.tagged(places[index], s.config.OutdoorTag) {
			continue
		}
		hours, err := s.weather.Hours(ctx, stop.Lat, stop.Lon)
		if err != nil {
			logger.Get(ctx).Info().Err(err).Msg("forecast not available")
			return problems, model.WeatherUnavailable
		}
		state = model.WeatherAvailable
		kind := s.badWeather(hours, stop, now)
		if kind == "" {
			continue
		}
		problem := stopProblem(stop, slices.Contains(required, stop.PlaceID))
		problem.Source = model.FromWeather
		problem.Kind, problem.Text = kind, fmt.Sprintf("Dự báo có %s khi nhóm ở %s", weatherNames[kind], stopLabel(stop))
		// One rainy day is one problem, except for a place that must not be missed.
		problem.Key = fmt.Sprintf("%s:%s", kind, tripDay(stop.ArriveAt))
		if problem.Urgent {
			problem.Key = problemKey(kind, stop)
		}
		problems = append(problems, problem)
	}
	return problems, state
}

var weatherNames = map[model.WarningKind]string{model.WarnStorm: "giông bão", model.WarnRain: "mưa"}

// badWeather is the worst of the hours that are still ahead of a visit.
func (s *warningService) badWeather(hours []WeatherHour, stop model.ItineraryItem, now time.Time) (worst model.WarningKind) {
	from := latest(stop.ArriveAt, now)
	for _, hour := range hours {
		if !hour.Until.After(from) || !hour.Until.Add(-time.Hour).Before(stop.DepartAt) {
			continue
		}
		if slices.Contains(s.config.Storm.Codes, hour.Code) || hour.GustKMH >= s.config.Storm.GustKMH {
			return model.WarnStorm
		}
		if hour.RainProbability >= s.config.Rain.Probability && hour.RainMM >= s.config.Rain.MMPerHour {
			worst = model.WarnRain
		}
	}
	return worst
}

func (s *warningService) Holiday(plan model.Plan, number int) []model.WarningProblem {
	date := planDate(plan, number)
	holiday, ok := s.holidayOn(date)
	if !ok || len(dayNumber(plan, number).Items) == 0 {
		return nil
	}
	midnight := dayMidnight(plan.StartDate, number)
	return []model.WarningProblem{{
		Key: fmt.Sprintf("%s:%s:%s", model.WarnHoliday, holiday.Name, holiday.From), Kind: model.WarnHoliday, Day: number,
		Text:     fmt.Sprintf("Ngày %s là dịp %s: giờ mở cửa có thể khác, nhóm nên hỏi trước từng địa điểm", midnight.Format("02/01"), holiday.Name),
		ArriveAt: midnight, Until: midnight.AddDate(0, 0, 1),
	}}
}

func (s *warningService) holidayOn(date string) (Holiday, bool) {
	index := slices.IndexFunc(s.config.Holidays, func(holiday Holiday) bool { return holiday.From <= date && date <= holiday.To })
	if index < 0 {
		return Holiday{}, false
	}
	return s.config.Holidays[index], true
}

func planDate(plan model.Plan, number int) string {
	return plan.StartDate.AddDate(0, 0, number-1).Format(time.DateOnly)
}

func (s *warningService) Untold(ctx context.Context, plan model.Plan, problems []model.WarningProblem, now time.Time) ([]model.WarningProblem, error) {
	return s.warnings.Untold(ctx, newWarning(plan, problems, now), s.limits(now))
}

func (s *warningService) Create(ctx context.Context, plan model.Plan, problems []model.WarningProblem, now time.Time) (bool, error) {
	return s.warnings.Create(ctx, newWarning(plan, problems, now), s.limits(now))
}

func newWarning(plan model.Plan, problems []model.WarningProblem, now time.Time) model.Warning {
	return model.Warning{TripID: plan.TripID, PlanID: plan.ID, Problems: problems, CreatedAt: now}
}

func (s *warningService) limits(now time.Time) repository.WarningLimits {
	return repository.WarningLimits{Day: tripDay(now), MaxMinor: s.config.MaxMinorPerDay, RetellAfter: s.config.RetellAfter}
}

func (s *warningService) Solve(ctx context.Context, plan model.Plan, solved func(model.WarningProblem) bool) error {
	return s.warnings.Solve(ctx, plan.TripID, plan.ID, solved)
}

func (s *warningService) Open(ctx context.Context, plan model.Plan, now time.Time) ([]model.Warning, error) {
	warnings, err := s.warnings.List(ctx, plan.TripID)
	if err != nil {
		return nil, err
	}
	stops := allStops(plan)
	// An urgent problem told again is shown as it was told last.
	newer := map[string]bool{}
	for i := range warnings {
		var keys []string
		for _, problem := range warnings[i].Problems {
			keys = append(keys, problem.Key)
		}
		warnings[i].Problems = slices.DeleteFunc(warnings[i].Problems, func(problem model.WarningProblem) bool {
			return newer[problem.Key] || problem.Solved || !problem.Until.After(now) || (problem.PlaceID != "" && !slices.ContainsFunc(stops, func(stop model.ItineraryItem) bool {
				return stop.PlaceID == problem.PlaceID && stop.ArriveAt.Equal(problem.ArriveAt)
			}))
		})
		for _, key := range keys {
			newer[key] = true
		}
		for p := range warnings[i].Problems {
			if warnings[i].Problems[p].PlanID != plan.ID {
				warnings[i].Problems[p].Options = nil
			}
		}
	}
	return slices.DeleteFunc(warnings, func(warning model.Warning) bool { return len(warning.Problems) == 0 }), nil
}

func (s *warningService) Unsent(ctx context.Context, now time.Time) ([]model.Warning, error) {
	warnings, err := s.warnings.Unsent(ctx)
	for i := range warnings {
		warnings[i].Problems = slices.DeleteFunc(warnings[i].Problems, func(problem model.WarningProblem) bool { return problem.Solved })
	}
	return slices.DeleteFunc(warnings, func(warning model.Warning) bool {
		return !slices.ContainsFunc(warning.Problems, func(problem model.WarningProblem) bool { return problem.Until.After(now) })
	}), err
}

func (s *warningService) Lease(ctx context.Context, warning *model.Warning) (bool, error) {
	return s.warnings.Lease(ctx, warning, s.config.DeliveryLease)
}

func (s *warningService) MarkNotified(ctx context.Context, id string) error {
	return s.warnings.MarkNotified(ctx, id)
}

func (s *warningService) MarkPosted(ctx context.Context, id string) error {
	return s.warnings.MarkPosted(ctx, id)
}

func (s *warningService) SaveWatch(ctx context.Context, tripID string, watch model.TripWatch) error {
	return s.warnings.SaveWatch(ctx, tripID, watch)
}

func (s *warningService) Watch(ctx context.Context, tripID string) (model.TripWatch, error) {
	return s.warnings.Watch(ctx, tripID)
}

func (s *warningService) Facts(plan model.Plan) map[int]model.DayFacts {
	facts := map[int]model.DayFacts{}
	for _, day := range plan.Days {
		if len(day.Items) == 0 {
			continue
		}
		first := day.Items[0]
		holiday, _ := s.holidayOn(planDate(plan, day.Day))
		sunrise, sunset := sunTimes(first.ArriveAt, first.Lat, first.Lon)
		facts[day.Day] = model.DayFacts{Sunrise: sunrise, Sunset: sunset, Holiday: holiday.Name}
	}
	return facts
}
