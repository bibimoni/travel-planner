package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// TripWatcher looks at every running chuyến đi and tells its nhóm when the lịch trình may no longer work. Every api
// replica runs it: a problem is stored under the nhóm's lock and sent under a lease, so the nhóm hears of it once. It
// never changes a lịch trình.
type TripWatcher struct {
	trips         service.TripService
	members       service.MemberService
	plans         service.PlanService
	places        service.PlaceService
	changes       service.AdjustmentService
	warnings      service.WarningService
	notifications service.NotificationService
	chat          service.MatrixService
	config        TripWatcherConfig
	// checkedAt is this replica's last look at time and weather.
	checkedAt time.Time
	// lookedAt is the lịch trình of each chuyến đi this replica last looked at completely.
	lookedAt map[string]string
}

type TripWatcherConfig struct {
	// Interval is between two looks for a chặng that starts within TrafficLead, CheckInterval between two at time and weather.
	Interval      time.Duration
	CheckInterval time.Duration
	TrafficLead   time.Duration
	// EveningBefore is the minute of the day from which tomorrow is looked at as well.
	EveningBefore int
	// Credits name each live source in words, with its address, as its terms ask.
	Credits map[model.WarningSource]string
}

func NewTripWatcher(trips service.TripService, members service.MemberService, plans service.PlanService, places service.PlaceService,
	changes service.AdjustmentService, warnings service.WarningService, notifications service.NotificationService, chat service.MatrixService,
	config TripWatcherConfig) *TripWatcher {
	return &TripWatcher{trips: trips, members: members, plans: plans, places: places, changes: changes, warnings: warnings,
		notifications: notifications, chat: chat, config: config, lookedAt: map[string]string{}}
}

// Run looks until ctx ends. A failure is logged and the next look tries again.
func (w *TripWatcher) Run(ctx context.Context) error {
	for {
		if err := w.Step(ctx, time.Now()); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("watch running trips")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(w.config.Interval):
		}
	}
}

// Step is one look at the given time. One chuyến đi that fails does not stop the others.
//
// shortcut: the chuyến đi are looked at one after another, share them out when a step takes as long as the interval.
func (w *TripWatcher) Step(ctx context.Context, now time.Time) error {
	trips, err := w.trips.Running(ctx)
	if err != nil {
		return err
	}
	places, err := w.places.Operating(ctx)
	if err != nil {
		return err
	}
	everything := now.Sub(w.checkedAt) >= w.config.CheckInterval
	if everything {
		w.checkedAt = now
	}
	var failures []error
	byID := make(map[string]model.Trip, len(trips))
	for _, trip := range trips {
		byID[trip.ID] = trip
		if err := w.look(ctx, trip, places, everything, now); err != nil {
			failures = append(failures, fmt.Errorf("trip %s: %w", trip.ID, err))
		}
	}
	unsent, err := w.warnings.Unsent(ctx, now)
	failures = append(failures, err)
	for _, warning := range unsent {
		if trip, ok := byID[warning.TripID]; ok {
			if err := w.tell(ctx, trip, warning); err != nil {
				failures = append(failures, fmt.Errorf("tell warning %s: %w", warning.ID, err))
			}
		}
	}
	return errors.Join(failures...)
}

// look finds the problems of one chuyến đi and stores those its nhóm has not heard of.
func (w *TripWatcher) look(ctx context.Context, trip model.Trip, places []service.Place, everything bool, now time.Time) (err error) {
	plan, err := w.plans.Get(ctx, trip.ScheduleID, trip.ID)
	if err != nil {
		return err
	}
	// A lịch trình that was changed is looked at completely at once, for what still holds in it.
	everything = everything || w.lookedAt[trip.ID] != plan.ID
	leg, due, err := w.changes.NextLeg(ctx, plan, places, now, w.config.TrafficLead)
	if err != nil {
		return err
	}
	watch := model.TripWatch{}
	if due {
		leg, watch.Traffic, due = w.warnings.Traffic(ctx, plan.ID, leg)
	}
	if due {
		defer func() {
			// Nothing was stored, so the next look asks about the road again.
			if err != nil {
				err = errors.Join(err, w.warnings.ReleaseTraffic(context.WithoutCancel(ctx), plan.ID, leg))
			}
		}()
	}
	if !due && !everything {
		return nil
	}
	asked, err := w.plans.Asked(ctx, service.PlanPart{Plan: plan, From: 1, To: plan.DayCount()})
	if err != nil {
		return err
	}
	var problems []model.WarningProblem
	looked, noForecast := map[int]bool{}, map[int]bool{}
	for _, day := range w.days(plan, everything, now) {
		var known *service.LegAhead
		if due && day == leg.Day {
			known = &leg
		}
		found, err := w.changes.Outlook(ctx, plan, places, asked.MustVisit, day, known, now)
		if err != nil {
			return err
		}
		problems = append(problems, found...)
		if !everything {
			continue
		}
		wet, state := w.warnings.Weather(ctx, plan, places, asked.MustVisit, day, now)
		looked[day], noForecast[day] = true, state == model.WeatherUnavailable
		// One day without a forecast is enough to say so.
		if watch.Weather == "" || watch.Weather == model.WeatherNotNeeded || state == model.WeatherUnavailable {
			watch.Weather = state
		}
		problems = append(append(problems, wet...), w.warnings.Holiday(plan, day)...)
	}
	if everything {
		watch.CheckedAt = &now
	}
	if err := w.warnings.SaveWatch(ctx, trip.ID, watch); err != nil {
		return err
	}
	var known *service.LegAhead
	if due {
		known = &leg
	}
	if err := w.warn(ctx, plan, places, asked.MustVisit, problems, known, now); err != nil {
		return err
	}
	if everything {
		// A problem of an earlier lịch trình is solved when this look could have found it and did not.
		if err := w.warnings.Solve(ctx, plan, func(old model.WarningProblem) bool {
			// A slow chặng the lịch trình still travels is only known to be clear when its road was just asked about.
			unknown := old.Source == model.FromWeather && noForecast[old.Day] || old.Leg != nil && plan.HasLeg(old.Day, *old.Leg) &&
				!(watch.Traffic == model.TrafficLive && askedAbout(plan, leg, old.Day, *old.Leg))
			return looked[old.Day] && !unknown && !slices.ContainsFunc(problems, func(found model.WarningProblem) bool { return found.Key == old.Key })
		}); err != nil {
			return err
		}
		w.lookedAt[trip.ID] = plan.ID
	}
	return nil
}

// askedAbout tells whether the chặng asked about in this look is this one.
func askedAbout(plan model.Plan, asked service.LegAhead, day int, leg model.WarningLeg) bool {
	return asked.Day == day && slices.ContainsFunc(plan.Days, func(planned model.PlanDay) bool { return planned.Day == day && planned.Leg(asked.Item) == leg })
}

// days are today and, from the configured evening hour on, tomorrow; between two full looks only today.
func (w *TripWatcher) days(plan model.Plan, everything bool, now time.Time) (days []int) {
	if today := service.DayOfPlan(plan, now); today > 0 {
		days = append(days, today)
	}
	if tomorrow := service.DayOfPlan(plan, now.AddDate(0, 0, 1)); everything && tomorrow > 0 && service.MinuteOfDay(now) >= float64(w.config.EveningBefore) {
		days = append(days, tomorrow)
	}
	return days
}

func (w *TripWatcher) warn(ctx context.Context, plan model.Plan, places []service.Place, required []string, problems []model.WarningProblem,
	leg *service.LegAhead, now time.Time) error {
	if len(problems) == 0 {
		return nil
	}
	problems, err := w.warnings.Untold(ctx, plan, problems, now)
	if err != nil {
		return err
	}
	for i := range problems {
		if problems[i].Seq == 0 {
			continue
		}
		if problems[i].Options, err = w.options(ctx, plan, places, required, problems[i], leg, now); err != nil {
			return err
		}
		if len(problems[i].Options) == 0 {
			problems[i].Text += ". Chưa có cách đổi nào giúp được"
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.SortStableFunc(problems, func(a, b model.WarningProblem) int {
		switch {
		case a.Urgent == b.Urgent:
			return 0
		case a.Urgent:
			return -1
		}
		return 1
	})
	_, err = w.warnings.Create(ctx, plan, problems, now)
	return err
}

// options are the ways a member could send as a đề xuất for the stop of a problem, each judged with the delay that is known.
func (w *TripWatcher) options(ctx context.Context, plan model.Plan, places []service.Place, required []string, problem model.WarningProblem,
	leg *service.LegAhead, now time.Time) ([]model.WarningOption, error) {
	found, _, err := w.changes.Alternatives(ctx, plan, places, problem.Day, problem.Seq, now)
	if err != nil {
		return nil, err
	}
	switch problem.Kind {
	case model.WarnLate, model.WarnBooking:
		ways, _, err := w.changes.Ways(ctx, plan, places, problem.Day, problem.Seq, now)
		if err != nil {
			return nil, err
		}
		found = append(found, ways...)
		if problem.Kind == model.WarnBooking {
			// The booking follows the last stop, so the slow road may be the way back after it.
			back, _, err := w.changes.Ways(ctx, plan, places, problem.Day, problem.Seq+1, now)
			if err != nil {
				return nil, err
			}
			found = append(found, back...)
		}
	case model.WarnRain, model.WarnStorm:
		// Half an hour later may be as wet, and the place next door has no roof either.
		before, _ := w.warnings.Weather(ctx, plan, places, required, problem.Day, now)
		found = slices.DeleteFunc(found, func(option model.Alternative) bool {
			after, _ := w.warnings.Weather(ctx, option.Plan, places, required, problem.Day, now)
			return len(after) >= len(before)
		})
	}
	before, err := w.changes.Outlook(ctx, plan, places, required, problem.Day, leg, now)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, held := range before {
		known[held.Key] = true
	}
	options := make([]model.WarningOption, 0, len(found))
	for _, option := range found {
		after, err := w.changes.Outlook(ctx, option.Plan, places, required, problem.Day, leg, now)
		if err != nil {
			return nil, err
		}
		// An option that keeps the problem, or makes another, helps nobody.
		if slices.ContainsFunc(after, func(left model.WarningProblem) bool { return left.Key == problem.Key || !known[left.Key] }) {
			continue
		}
		options = append(options, model.WarningOption{Kind: option.Kind, Day: option.Day, Seq: option.Seq, PlaceID: option.PlaceID, Mode: option.Mode,
			Revision: option.Revision, Summary: option.Summary, CostDeltaVND: option.Plan.TotalCostVND - plan.TotalCostVND})
	}
	return options, nil
}

// tell sends one cảnh báo to the members and the hội thoại. What fails is tried again once the lease is over.
func (w *TripWatcher) tell(ctx context.Context, trip model.Trip, warning model.Warning) error {
	if mine, err := w.warnings.Lease(ctx, &warning); err != nil || !mine {
		return err
	}
	title := "Cảnh báo hành trình: " + trip.Name
	texts := make([]string, 0, len(warning.Problems))
	credits := ""
	for _, problem := range warning.Problems {
		texts = append(texts, problem.Text)
		if credit := w.config.Credits[problem.Source]; !strings.Contains(credits, credit) {
			credits += " " + credit + "."
		}
	}
	body := strings.Join(texts, ". ") + ". Lịch trình chưa thay đổi." + credits
	link := tripLink(trip.ID) + "/live?warning=" + warning.ID
	var failures []error
	if warning.NotifiedAt == nil {
		members, err := w.members.List(ctx, trip.GroupID)
		if err == nil {
			err = w.notifications.Notify(ctx, memberIDs(members), model.NotificationEventTripWarning,
				model.NotificationPayload{Title: title, Body: body, Link: link}, []model.NotificationChannel{model.NotifyChannelInApp})
		}
		if err == nil {
			err = w.warnings.MarkNotified(context.WithoutCancel(ctx), warning.ID)
		}
		failures = append(failures, err)
	}
	if warning.PostedAt == nil {
		err := w.chat.SendNotice(ctx, chatRoom(trip), warning.ID+":warning", title+". "+body+" Xem các lựa chọn tại "+link)
		if err == nil {
			err = w.warnings.MarkPosted(context.WithoutCancel(ctx), warning.ID)
		}
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}
