package logger

import "context"

type scenarioKey struct{}

// WithScenario carries the benchmark scenario to database and Redis span hooks.
func WithScenario(ctx context.Context, scenario string) context.Context {
	return context.WithValue(ctx, scenarioKey{}, scenario)
}

// Scenario returns the benchmark scenario carried by ctx, or "".
func Scenario(ctx context.Context) string {
	value, _ := ctx.Value(scenarioKey{}).(string)
	return value
}
