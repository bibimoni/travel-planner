package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

var redisTracer = otel.Tracer("harmotrek-api")

type otelRedisHook struct{}

func (otelRedisHook) DialHook(next redis.DialHook) redis.DialHook { return next }

func (otelRedisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if !trace.SpanFromContext(ctx).SpanContext().IsValid() {
			return next(ctx, cmd)
		}
		attrs := []attribute.KeyValue{
			attribute.String("db.system", "redis"),
			attribute.String("db.operation", cmd.Name()),
		}
		if scenario := logger.Scenario(ctx); scenario != "" {
			attrs = append(attrs, attribute.String("bench.scenario", scenario))
		}
		ctx, span := redisTracer.Start(ctx, "redis."+cmd.Name(),
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(attrs...),
		)
		defer span.End()
		return next(ctx, cmd)
	}
}

func (otelRedisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		if !trace.SpanFromContext(ctx).SpanContext().IsValid() {
			return next(ctx, cmds)
		}
		attrs := []attribute.KeyValue{attribute.String("db.system", "redis")}
		if scenario := logger.Scenario(ctx); scenario != "" {
			attrs = append(attrs, attribute.String("bench.scenario", scenario))
		}
		ctx, span := redisTracer.Start(ctx, "redis.pipeline",
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(attrs...),
		)
		defer span.End()
		return next(ctx, cmds)
	}
}

func NewRedis(ctx context.Context, url string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis URL: %w", err)
	}
	client := redis.NewClient(options)
	client.AddHook(otelRedisHook{})
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}
