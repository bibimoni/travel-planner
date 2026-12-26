package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// AskUserCall is the persisted browser-form contract emitted by the Harness tool.
type AskUserCall struct {
	Questions []AskUserQuestion `json:"questions"`
	Reason    string            `json:"reason,omitempty"`
	Kind      string            `json:"kind,omitempty"`
	Places    []AskUserPlace    `json:"places,omitempty"`
	Warnings  []AskUserNotice   `json:"warnings,omitempty"`
	Unapplied []AskUserNotice   `json:"unapplied,omitempty"`
	Conflicts []AskUserNotice   `json:"conflicts,omitempty"`
	Part      *PlanPartRef      `json:"part,omitempty"`
	// Outline is the drafted khung a trip_outline form shows; what the sender leaves alone stays as it is here.
	Outline *Outline `json:"outline,omitempty"`
}

// PlanPartRef names the days of a phương án a review form speaks of; the other days are kept.
type PlanPartRef struct {
	PlanID  string `json:"plan_id"`
	FromDay int    `json:"from_day"`
	ToDay   int    `json:"to_day"`
	// Rest marks the rest of a running chuyến đi: the answer becomes a đề xuất điều chỉnh, not a phương án.
	Rest bool `json:"rest,omitempty"`
	// OutlineVersion is set for a whole new phương án over the confirmed khung; PlanID is then empty.
	OutlineVersion int `json:"outline_version,omitempty"`
	// SkipDestinationID is the điểm đến a running chuyến đi leaves out; FreeDays is the sender's answer about its days.
	SkipDestinationID string `json:"skip_destination_id,omitempty"`
	FreeDays          string `json:"free_days,omitempty"`
}

type AskUserQuestion struct {
	ID          string          `json:"id"`
	Prompt      string          `json:"prompt"`
	Type        string          `json:"type"`
	Required    bool            `json:"required,omitempty"`
	Options     []AskUserOption `json:"options,omitempty"`
	Min         *float64        `json:"min,omitempty"`
	Max         *float64        `json:"max,omitempty"`
	Value       any             `json:"value,omitempty"`
	Source      string          `json:"source,omitempty"`
	SourceLabel string          `json:"source_label,omitempty"`
	ReadOnly    bool            `json:"read_only,omitempty"`
}

type AskUserPlace struct {
	PlaceID     string `json:"place_id"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	SourceLabel string `json:"source_label"`
	Required    bool   `json:"required,omitempty"`
	Preferred   bool   `json:"preferred,omitempty"`
}

type AskUserNotice struct {
	Text  string `json:"text"`
	Quote string `json:"quote,omitempty"`
}

type AskUserOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// UnmarshalJSON normalizes numeric option values from stored model calls to the form's string values.
func (o *AskUserOption) UnmarshalJSON(data []byte) error {
	var raw struct {
		Value json.RawMessage `json:"value"`
		Label string          `json:"label"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*o = AskUserOption{Label: raw.Label}
	if len(raw.Value) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw.Value, &o.Value); err == nil {
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(raw.Value, &number); err != nil {
		return err
	}
	o.Value = number.String()
	return nil
}

type AskUserResult struct {
	Answers map[string]any `json:"answers"`
	Skipped []string       `json:"skipped"`
}

// ParseAskUser validates the stored call before using its questions as validation rules.
func ParseAskUser(raw json.RawMessage) (AskUserCall, error) {
	var call AskUserCall
	if err := json.Unmarshal(raw, &call); err != nil {
		return call, err
	}
	if len(call.Questions) == 0 {
		return call, fmt.Errorf("ask_user requires at least one question")
	}
	ids := map[string]bool{}
	for _, question := range call.Questions {
		if question.ID == "" || question.Prompt == "" || ids[question.ID] {
			return call, fmt.Errorf("ask_user question ids and prompts must be non-empty and unique")
		}
		ids[question.ID] = true
		switch question.Type {
		case "choice", "multi_choice":
			if len(question.Options) == 0 {
				return call, fmt.Errorf("ask_user %s requires options", question.Type)
			}
			values := map[string]bool{}
			for _, option := range question.Options {
				if option.Value == "" || option.Label == "" || values[option.Value] {
					return call, fmt.Errorf("ask_user option values and labels must be non-empty and unique")
				}
				values[option.Value] = true
			}
		case "text", "integer", "vnd", "number", "date", "time", "confirm", "place":
		default:
			return call, fmt.Errorf("unknown ask_user question type %q", question.Type)
		}
	}
	return call, nil
}

// AnswerAskUser returns normalized values in question order; optional omissions are skips.
func AnswerAskUser(call AskUserCall, supplied map[string]any) (AskUserResult, error) {
	result := AskUserResult{Answers: map[string]any{}, Skipped: []string{}}
	fields := InvalidFields{}
	known := map[string]bool{}
	for _, question := range call.Questions {
		known[question.ID] = true
	}
	for id := range supplied {
		if !known[id] {
			fields["answers."+id] = RuleNotAllowed
		}
	}
	for _, question := range call.Questions {
		value, present := supplied[question.ID]
		if question.ReadOnly {
			result.Skipped = append(result.Skipped, question.ID)
			continue
		}
		if !present {
			if question.Required {
				fields["answers."+question.ID] = RuleRequired
			} else {
				result.Skipped = append(result.Skipped, question.ID)
			}
			continue
		}
		normalized, rule := answerValue(question, value)
		if rule != "" {
			fields["answers."+question.ID] = rule
			continue
		}
		result.Answers[question.ID] = normalized
	}
	if len(fields) > 0 {
		return AskUserResult{}, fields
	}
	return result, nil
}

// SkipAskUser is the tool result when the member types instead of using the form.
func SkipAskUser(call AskUserCall) AskUserResult {
	result := AskUserResult{Answers: map[string]any{}, Skipped: make([]string, 0, len(call.Questions))}
	for _, question := range call.Questions {
		result.Skipped = append(result.Skipped, question.ID)
	}
	return result
}

func answerValue(question AskUserQuestion, value any) (any, Rule) {
	switch question.Type {
	case "integer", "vnd":
		number, ok := value.(json.Number)
		if !ok {
			return nil, RuleType
		}
		integer, err := number.Int64()
		if err != nil {
			return nil, RuleType
		}
		if question.Min != nil && float64(integer) < *question.Min || question.Max != nil && float64(integer) > *question.Max {
			return nil, RuleInvalid
		}
		return integer, ""
	case "number":
		number, ok := value.(json.Number)
		if !ok {
			return nil, RuleType
		}
		decimal, err := number.Float64()
		if err != nil {
			return nil, RuleType
		}
		if question.Min != nil && decimal < *question.Min || question.Max != nil && decimal > *question.Max {
			return nil, RuleInvalid
		}
		return decimal, ""
	case "confirm":
		confirmed, ok := value.(bool)
		if !ok {
			return nil, RuleType
		}
		return confirmed, ""
	case "multi_choice":
		values, ok := value.([]any)
		if !ok {
			return nil, RuleType
		}
		allowed := optionValues(question.Options)
		seen := map[string]bool{}
		answer := make([]string, 0, len(values))
		for _, item := range values {
			choice, ok := item.(string)
			if !ok {
				return nil, RuleType
			}
			if !allowed[choice] || seen[choice] {
				return nil, RuleInvalid
			}
			seen[choice] = true
			answer = append(answer, choice)
		}
		if question.Required && len(answer) == 0 {
			return nil, RuleRequired
		}
		return answer, ""
	case "choice":
		choice, ok := value.(string)
		if !ok {
			return nil, RuleType
		}
		if !optionValues(question.Options)[choice] {
			return nil, RuleInvalid
		}
		return choice, ""
	case "text", "place", "date", "time":
		text, ok := value.(string)
		if !ok {
			return nil, RuleType
		}
		if question.Required && strings.TrimSpace(text) == "" {
			return nil, RuleRequired
		}
		if question.Type == "date" {
			if parsed, err := time.Parse("2006-01-02", text); err != nil || parsed.Format("2006-01-02") != text {
				return nil, RuleFormat
			}
		}
		if question.Type == "time" {
			if parsed, err := time.Parse("15:04", text); err != nil || parsed.Format("15:04") != text {
				return nil, RuleFormat
			}
		}
		return text, ""
	}
	return nil, RuleInvalid
}

func optionValues(options []AskUserOption) map[string]bool {
	values := make(map[string]bool, len(options))
	for _, option := range options {
		values[option.Value] = true
	}
	return values
}
