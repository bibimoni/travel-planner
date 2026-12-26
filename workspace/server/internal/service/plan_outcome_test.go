package service

import (
	"strings"
	"testing"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestNotFoundOutcomeOffersRelaxationsAsOptions(t *testing.T) {
	toBudget := int64(620000)
	toDays := int64(3)
	toLeg := int64(45)
	outcome := notFoundOutcome(SolveOutput{
		Relax: []model.PlanRelaxation{
			{Field: "budget_vnd", To: &toBudget},
			{Field: "days", To: &toDays},
			{Field: "must_visit", Drop: "Hỏa Lò"},
			{Field: "max_leg_minutes", To: &toLeg},
		},
	}, "")
	if !strings.Contains(outcome.Detail, "Có thể thử ") {
		t.Fatalf("detail is not worded as an option: %q", outcome.Detail)
	}
	if strings.Contains(outcome.Detail, "ít nhất") {
		t.Fatalf("option wording claims a minimum: %q", outcome.Detail)
	}
	for _, want := range []string{"với ngân sách 620.000 VND", "với 3 ngày", "'Hỏa Lò'", "với giới hạn quãng di chuyển 45 phút", " hoặc "} {
		if !strings.Contains(outcome.Detail, want) {
			t.Fatalf("detail %q lacks %q", outcome.Detail, want)
		}
	}
	if len(outcome.Relax) != 4 {
		t.Fatalf("relax options lost: %d", len(outcome.Relax))
	}
}

func TestNotFoundOutcomeFallbackAndNoCause(t *testing.T) {
	outcome := notFoundOutcome(SolveOutput{}, "")
	if outcome.Detail != model.NotFoundInTimeFallback {
		t.Fatalf("detail = %q, want fallback", outcome.Detail)
	}
	if len(outcome.Relax) != 0 {
		t.Fatalf("unexpected relax: %v", outcome.Relax)
	}
	if got := model.NotFoundInTime(outcome.Detail).Message; got != model.NotFoundInTimeFallback {
		t.Fatalf("message = %q", got)
	}
}

func TestInfeasibleOutcomeDoesNotClaimAnUnprovenMinimum(t *testing.T) {
	timeTo := int64(3)
	timeOutcome := infeasibleOutcome(SolveOutput{
		Constraint: &[]string{"time"}[0],
		Relax:      []model.PlanRelaxation{{Field: "days", To: &timeTo}},
	}, "")
	timeMessage := model.NoFeasiblePlan(timeOutcome.Detail).Message
	timeWant := "Không lập được phương án: Có thể thử với 3 ngày cho các địa điểm bắt buộc."
	if timeMessage != timeWant {
		t.Fatalf("member reads %q, want %q", timeMessage, timeWant)
	}
	to := int64(620000)
	outcome := infeasibleOutcome(SolveOutput{
		Constraint: &[]string{"budget"}[0],
		Relax:      []model.PlanRelaxation{{Field: "budget_vnd", To: &to}},
	}, "")
	if strings.Contains(outcome.Detail, "ít nhất") {
		t.Fatalf("detail claims a minimum that was not proven: %q", outcome.Detail)
	}
	if !strings.Contains(outcome.Detail, "620.000") {
		t.Fatalf("detail lacks the working budget option: %q", outcome.Detail)
	}
	whole := model.NoFeasiblePlan(outcome.Detail).Message
	want := "Không lập được phương án: Có thể thử với ngân sách 620.000 VND cho các địa điểm bắt buộc."
	if whole != want {
		t.Fatalf("member reads %q, want %q", whole, want)
	}
}
