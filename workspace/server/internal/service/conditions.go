package service

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// ConditionSet is the LLM's one-pass reading of the trip's notes. Values stay optional on
// input so Gin, rather than the model, can fill a level's configured midpoint.
type ConditionSet struct {
	Members   []ConditionMember `json:"members"`
	Unapplied []ConditionNote   `json:"unapplied"`
}

// effectsOnly drops the words of the members' notes: what a condition does is enough to apply it again.
func (c ConditionSet) effectsOnly() ConditionSet {
	out := ConditionSet{Members: make([]ConditionMember, 0, len(c.Members)), Unapplied: []ConditionNote{}}
	for _, member := range c.Members {
		kept := ConditionMember{Member: member.Member}
		for _, condition := range member.Conditions {
			effects := make([]ConditionEffect, 0, len(condition.Effects))
			for _, effect := range condition.Effects {
				effect.Why = ""
				effects = append(effects, effect)
			}
			kept.Conditions = append(kept.Conditions, MemberCondition{Effects: effects})
		}
		out.Members = append(out.Members, kept)
	}
	return out
}

type ConditionMember struct {
	Member     string            `json:"member"`
	Conditions []MemberCondition `json:"conditions"`
}

type MemberCondition struct {
	Quote   string            `json:"quote"`
	Label   string            `json:"label"`
	Effects []ConditionEffect `json:"effects"`
}

type ConditionEffect struct {
	Kind  string          `json:"kind"`
	Match *ConditionMatch `json:"match,omitempty"`
	Level string          `json:"level,omitempty"`
	Value *float64        `json:"value,omitempty"`
	Hours []int           `json:"hours,omitempty"`
	When  *ConditionWhen  `json:"when,omitempty"`
	Why   string          `json:"why,omitempty"`
}

type ConditionMatch struct {
	TagsAny []string `json:"tags_any"`
}

type ConditionWhen struct {
	Factor string `json:"factor"`
}

type ConditionNote struct {
	Quote string `json:"quote"`
	Why   string `json:"why"`
}

// ConditionEffectBounds bounds one quantified effect's absolute and per-level values.
type ConditionEffectBounds struct {
	Absolute [2]float64            `koanf:"absolute"`
	Levels   map[string][2]float64 `koanf:"levels"`
}

// ConditionLimits contains all condition safety limits from plans.conditions.
type ConditionLimits struct {
	Effects          map[string]ConditionEffectBounds
	MinFatigueFactor float64
	MaxExcludedShare float64
}

type ConditionIssue struct {
	Field   string
	Rule    string
	Message string
	Got     any
}

// ConditionValidationError collects repairable LLM output errors in one tool response.
type ConditionValidationError struct{ Issues []ConditionIssue }

func (e *ConditionValidationError) Error() string { return "inferred conditions are invalid" }

type PlanConditionEffect struct {
	Kind  string
	Level string
	Text  string
}

type PlanCondition struct {
	MemberID   string
	MemberName string
	Quote      string
	Label      string
	Source     string
	Effects    []PlanConditionEffect
}

type PlanParameterMessage struct {
	Text     string
	Quote    string
	MemberID string
	PlaceID  string
}

type conditionValueFactor struct {
	tags  []string
	value float64
}

type conditionAvoidHours struct {
	tags []string
	from int
	to   int
}

type conditionResolution struct {
	normalized    ConditionSet
	conditions    []PlanCondition
	warnings      []PlanParameterMessage
	unapplied     []PlanParameterMessage
	conflicts     []PlanParameterMessage
	fatigue       map[string]float64
	valueFactors  map[string][]conditionValueFactor
	excluded      map[string]bool
	avoidHours    []conditionAvoidHours
	maxLegMinutes map[string]float64
	// earliestMinute is the minute of the clock the whole nhóm leaves at the earliest; the latest wish counts.
	earliestMinute float64
}

type conditionInput struct {
	inferred        *ConditionSet
	externalFactors map[string]any
	members         map[string]string
	required        map[string]bool
	places          []Place
	limits          ConditionLimits
	tagRules        []PlaceTagRule
}

var quantifiedConditionKinds = []string{"fatigue_scale", "value_factor", "max_leg_minutes", "day_start"}

func resolveConditions(in conditionInput) (conditionResolution, error) {
	resolved := conditionResolution{
		normalized: ConditionSet{Members: []ConditionMember{}, Unapplied: append([]ConditionNote{}, conditionNotes(in.inferred)...)},
		conditions: []PlanCondition{}, warnings: []PlanParameterMessage{}, unapplied: []PlanParameterMessage{}, conflicts: []PlanParameterMessage{},
		fatigue: map[string]float64{}, valueFactors: map[string][]conditionValueFactor{}, excluded: map[string]bool{},
		avoidHours: []conditionAvoidHours{}, maxLegMinutes: map[string]float64{},
	}
	for _, note := range conditionNotes(in.inferred) {
		resolved.unapplied = append(resolved.unapplied, plainUnapplied("", note.Quote, note.Why))
	}
	if in.inferred == nil {
		return resolved, nil
	}

	whitelist := map[string]bool{}
	for _, rule := range in.tagRules {
		if rule.Tag != "" {
			whitelist[rule.Tag] = true
		}
	}
	requestedExclusions := map[string]bool{}
	issues := []ConditionIssue{}
	for _, member := range in.inferred.Members {
		name, known := in.members[member.Member]
		if !known {
			issues = append(issues, ConditionIssue{Field: "inferred", Rule: "UNKNOWN_MEMBER", Got: member.Member,
				Message: "Ghi chú tình trạng gắn với một thành viên không có trong chuyến đi."})
			continue
		}
		normalizedMember := ConditionMember{Member: member.Member, Conditions: []MemberCondition{}}
		for _, condition := range member.Conditions {
			view := PlanCondition{MemberID: member.Member, MemberName: name, Quote: condition.Quote, Label: condition.Label,
				Source: PlanParameterSourceInferred, Effects: []PlanConditionEffect{}}
			normalizedCondition := MemberCondition{Quote: condition.Quote, Label: condition.Label, Effects: []ConditionEffect{}}
			for _, effect := range condition.Effects {
				issue := validateConditionEffect(effect, in.limits)
				if issue != nil {
					issues = append(issues, *issue)
					continue
				}
				if effect.When != nil && !conditionWhenApplies(*effect.When, in.externalFactors) {
					continue
				}
				if effect.Match != nil {
					unknown := false
					for _, tag := range effect.Match.TagsAny {
						if !whitelist[tag] {
							unknown = true
							break
						}
					}
					if unknown {
						note := ConditionNote{Quote: condition.Quote, Why: "Ghi chú chưa khớp với đặc điểm địa điểm đã biết."}
						resolved.normalized.Unapplied = append(resolved.normalized.Unapplied, note)
						resolved.unapplied = append(resolved.unapplied, plainUnapplied(member.Member, note.Quote, note.Why))
						continue
					}
				}
				normalized := effect
				if slices.Contains(quantifiedConditionKinds, effect.Kind) && effect.Value == nil {
					level := in.limits.Effects[effect.Kind].Levels[effect.Level]
					midpoint := (level[0] + level[1]) / 2
					normalized.Value = &midpoint
				}
				if slices.Contains(quantifiedConditionKinds, effect.Kind) && !insideRange(*normalized.Value, in.limits.Effects[effect.Kind].Levels[effect.Level]) {
					resolved.warnings = append(resolved.warnings, PlanParameterMessage{MemberID: member.Member, Quote: condition.Quote,
						Text: fmt.Sprintf("Tác động suy ra từ ghi chú của %s khác mức %s đã chọn nhưng vẫn nằm trong giới hạn an toàn.", name, effect.Level)})
				}
				normalizedCondition.Effects = append(normalizedCondition.Effects, normalized)
				view.Effects = append(view.Effects, PlanConditionEffect{Kind: effect.Kind, Level: effect.Level, Text: conditionEffectSentence(normalized)})
				applyConditionEffect(&resolved, requestedExclusions, member.Member, normalized)
			}
			if len(normalizedCondition.Effects) > 0 {
				normalizedMember.Conditions = append(normalizedMember.Conditions, normalizedCondition)
				resolved.conditions = append(resolved.conditions, view)
			}
		}
		if len(normalizedMember.Conditions) > 0 {
			resolved.normalized.Members = append(resolved.normalized.Members, normalizedMember)
		}
	}
	if len(issues) > 0 {
		return conditionResolution{}, &ConditionValidationError{Issues: issues}
	}

	conditionCaps(&resolved, requestedExclusions, in)
	return resolved, nil
}

func conditionNotes(inferred *ConditionSet) []ConditionNote {
	if inferred == nil {
		return nil
	}
	return inferred.Unapplied
}

func validateConditionEffect(effect ConditionEffect, limits ConditionLimits) *ConditionIssue {
	switch effect.Kind {
	case "fatigue_scale", "value_factor", "max_leg_minutes", "day_start":
		bounds, ok := limits.Effects[effect.Kind]
		_, hasLevel := bounds.Levels[effect.Level]
		if !ok || !hasLevel {
			return &ConditionIssue{Field: "inferred", Rule: "INVALID_LEVEL", Got: effect.Level,
				Message: "Mức tác động phải là nhẹ, vừa hoặc nặng."}
		}
		// fatigue_scale, max_leg_minutes and day_start act on the member/group as a whole; a place match
		// would be silently dropped, so the model is asked to use a place effect instead.
		if effect.Kind != "value_factor" && effect.Match != nil {
			return &ConditionIssue{Field: "inferred", Rule: "MATCH_NOT_SUPPORTED", Got: effect.Match,
				Message: "Tác động này áp dụng cho cả chuyến đi, không theo đặc điểm địa điểm; hãy bỏ match hoặc dùng value_factor, exclude hay avoid_hours cho địa điểm."}
		}
		if effect.Value == nil {
			return nil
		}
		value := *effect.Value
		if math.IsNaN(value) || math.IsInf(value, 0) || !insideRange(value, bounds.Absolute) {
			return &ConditionIssue{Field: "inferred", Rule: "OUT_OF_RANGE", Got: value,
				Message: "Mức tác động vượt giới hạn cho phép; hãy chọn một mức nhẹ, vừa hoặc nặng hợp lý hơn."}
		}
	case "exclude":
	case "avoid_hours":
		if len(effect.Hours) != 2 || effect.Hours[0] < 0 || effect.Hours[1] > 24 || effect.Hours[0] >= effect.Hours[1] {
			return &ConditionIssue{Field: "inferred", Rule: "INVALID_HOURS", Got: effect.Hours,
				Message: "Khoảng giờ cần tránh phải nằm trong cùng một ngày và có giờ bắt đầu trước giờ kết thúc."}
		}
	default:
		return &ConditionIssue{Field: "inferred", Rule: "UNSUPPORTED_KIND", Got: effect.Kind,
			Message: "Cách diễn giải tình trạng chưa được hỗ trợ; hãy nêu nhu cầu về di chuyển, thời gian hoặc địa điểm."}
	}
	if slices.Contains([]string{"value_factor", "exclude", "avoid_hours"}, effect.Kind) &&
		(effect.Match == nil || len(effect.Match.TagsAny) == 0) {
		return &ConditionIssue{Field: "inferred", Rule: "MATCH_REQUIRED", Got: effect.Match,
			Message: "Tác động lên địa điểm cần nêu rõ đặc điểm địa điểm liên quan."}
	}
	return nil
}

func insideRange(value float64, bounds [2]float64) bool {
	return value >= bounds[0] && value <= bounds[1]
}

func conditionWhenApplies(when ConditionWhen, factors map[string]any) bool {
	if len(factors) == 0 {
		return true
	}
	value, known := factors[when.Factor]
	return known && value != nil && value != false
}

func applyConditionEffect(resolved *conditionResolution, exclusions map[string]bool, memberID string, effect ConditionEffect) {
	switch effect.Kind {
	case "fatigue_scale":
		value := *effect.Value
		if current, ok := resolved.fatigue[memberID]; !ok || value < current {
			resolved.fatigue[memberID] = value
		}
	case "value_factor":
		resolved.valueFactors[memberID] = append(resolved.valueFactors[memberID], conditionValueFactor{tags: effect.Match.TagsAny, value: *effect.Value})
	case "exclude":
		for _, tag := range effect.Match.TagsAny {
			exclusions[tag] = true
		}
	case "avoid_hours":
		resolved.avoidHours = append(resolved.avoidHours, conditionAvoidHours{tags: effect.Match.TagsAny, from: effect.Hours[0] * 60, to: effect.Hours[1] * 60})
	case "max_leg_minutes":
		value := *effect.Value
		if current, ok := resolved.maxLegMinutes[memberID]; !ok || value < current {
			resolved.maxLegMinutes[memberID] = value
		}
	case "day_start":
		resolved.earliestMinute = max(resolved.earliestMinute, math.Round(*effect.Value*60))
	}
}

func conditionCaps(resolved *conditionResolution, exclusionTags map[string]bool, in conditionInput) {
	for memberID, factor := range resolved.fatigue {
		if factor < in.limits.MinFatigueFactor {
			resolved.fatigue[memberID] = in.limits.MinFatigueFactor
			resolved.warnings = append(resolved.warnings, PlanParameterMessage{MemberID: memberID,
				Text: "Mức giảm sức chịu đựng đã được giữ ở giới hạn an toàn của hệ thống."})
		}
	}

	needed := map[string]bool{}
	for _, place := range in.places {
		if place.Kind == "base" {
			continue
		}
		tags := derivePlaceTags(place, in.tagRules)
		for tag := range exclusionTags {
			if slices.Contains(tags, tag) {
				needed[place.PlaceID] = true
			}
		}
	}
	for _, place := range in.places {
		if needed[place.PlaceID] && in.required[place.PlaceID] {
			resolved.conflicts = append(resolved.conflicts, PlanParameterMessage{PlaceID: place.PlaceID,
				Text: fmt.Sprintf("%s vừa là địa điểm bắt buộc vừa bị loại do tình trạng. Hãy bỏ một trong hai lựa chọn.", place.Name)})
		}
	}

	total := 0
	for _, place := range in.places {
		if place.Kind != "base" {
			total++
		}
	}
	allowed := int(math.Floor(float64(total) * in.limits.MaxExcludedShare))
	excluded := 0
	for _, place := range in.places {
		if !needed[place.PlaceID] {
			continue
		}
		if excluded < allowed {
			resolved.excluded[place.PlaceID] = true
			excluded++
		}
	}
	if len(needed) > allowed {
		resolved.warnings = append(resolved.warnings, PlanParameterMessage{
			Text: "Chỉ một phần địa điểm được loại để lịch trình còn đủ lựa chọn; các địa điểm vượt giới hạn vẫn được giữ lại."})
	}
}

func conditionEffectSentence(effect ConditionEffect) string {
	switch effect.Kind {
	case "fatigue_scale":
		return "Nên đi lại và tham quan với cường độ nhẹ nhàng hơn."
	case "value_factor":
		return "Nên ưu tiên những địa điểm phù hợp với thể trạng hơn."
	case "exclude":
		return "Không đưa những địa điểm không thể tiếp cận vào lịch trình."
	case "avoid_hours":
		return "Tránh những địa điểm không phù hợp trong khung giờ bất lợi."
	case "max_leg_minutes":
		return "Giữ mỗi chặng di chuyển đủ ngắn để nghỉ ngơi."
	case "day_start":
		minute := int(math.Round(*effect.Value * 60))
		return fmt.Sprintf("Không rời khách sạn trước %02d:%02d mỗi ngày.", minute/60, minute%60)
	default:
		return "Điều chỉnh lịch trình theo tình trạng đã ghi nhận."
	}
}

func plainUnapplied(memberID, quote, why string) PlanParameterMessage {
	why = strings.TrimSpace(why)
	if why == "" {
		why = "Chưa có cách áp dụng ghi chú này vào lịch trình."
	}
	return PlanParameterMessage{MemberID: memberID, Quote: quote, Text: fmt.Sprintf("Chưa áp dụng “%s”: %s", quote, why)}
}

func tagsMatch(effectTags, placeTags []string) bool {
	for _, wanted := range effectTags {
		if slices.Contains(placeTags, wanted) {
			return true
		}
	}
	return false
}

// cutWindows subtracts one clock-time interval, retaining both sides when it splits a window.
func cutWindows(windows []Window, from, to int) []Window {
	cut := make([]Window, 0, len(windows)+1)
	for _, window := range windows {
		if window.Close <= from || window.Open >= to {
			cut = append(cut, window)
			continue
		}
		if window.Open < from {
			cut = append(cut, Window{Open: window.Open, Close: min(window.Close, from)})
		}
		if window.Close > to {
			cut = append(cut, Window{Open: max(window.Open, to), Close: window.Close})
		}
	}
	return cut
}
