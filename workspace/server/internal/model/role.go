package model

import "context"

type AdminRole string

const (
	AdminSystem   AdminRole = "system"
	AdminBusiness AdminRole = "business"
)

type MemberRole string

const (
	MemberTraveler MemberRole = "member"
	MemberDeputy   MemberRole = "deputy"
	MemberLeader   MemberRole = "leader"
)

var memberRank = map[MemberRole]int{MemberTraveler: 1, MemberDeputy: 2, MemberLeader: 3}

func (r MemberRole) AtLeast(min MemberRole) bool {
	return memberRank[r] > 0 && memberRank[r] >= memberRank[min]
}

type Principal struct {
	UserID    string
	SessionID string
	AdminRole AdminRole
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// RunPrincipal is the narrow identity behind a run token: one run, one sender, one chuyến đi.
type RunPrincipal struct {
	RequestID string
	UserID    string
	TripID    string
	Tools     []string
}

type runPrincipalKey struct{}

func WithRunPrincipal(ctx context.Context, p RunPrincipal) context.Context {
	return context.WithValue(ctx, runPrincipalKey{}, p)
}

func RunPrincipalFrom(ctx context.Context) (RunPrincipal, bool) {
	p, ok := ctx.Value(runPrincipalKey{}).(RunPrincipal)
	return p, ok
}
