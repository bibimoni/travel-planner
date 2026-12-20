package database

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

const gormSpanSetting = "harmotrek.otel.span"

var dbTracer = otel.Tracer("harmotrek-api")

// InstallTracing registers GORM callbacks that emit one client span per SQL operation
// only when the operation is inside an active request trace.
func InstallTracing(db *gorm.DB) {
	_ = db.Callback().Query().Before("gorm:query").Register("harmotrek:query:before", beforeDB("query"))
	_ = db.Callback().Query().After("gorm:query").Register("harmotrek:query:after", afterDB)
	_ = db.Callback().Create().Before("gorm:create").Register("harmotrek:create:before", beforeDB("create"))
	_ = db.Callback().Create().After("gorm:create").Register("harmotrek:create:after", afterDB)
	_ = db.Callback().Update().Before("gorm:update").Register("harmotrek:update:before", beforeDB("update"))
	_ = db.Callback().Update().After("gorm:update").Register("harmotrek:update:after", afterDB)
	_ = db.Callback().Delete().Before("gorm:delete").Register("harmotrek:delete:before", beforeDB("delete"))
	_ = db.Callback().Delete().After("gorm:delete").Register("harmotrek:delete:after", afterDB)
	_ = db.Callback().Row().Before("gorm:row").Register("harmotrek:row:before", beforeDB("row"))
	_ = db.Callback().Row().After("gorm:row").Register("harmotrek:row:after", afterDB)
	_ = db.Callback().Raw().Before("gorm:raw").Register("harmotrek:raw:before", beforeDB("raw"))
	_ = db.Callback().Raw().After("gorm:raw").Register("harmotrek:raw:after", afterDB)
}

func beforeDB(operation string) func(*gorm.DB) {
	return func(tx *gorm.DB) {
		if tx.Statement == nil {
			return
		}
		ctx := tx.Statement.Context
		if ctx == nil {
			ctx = context.Background()
		}
		if !trace.SpanFromContext(ctx).SpanContext().IsValid() {
			return
		}
		attrs := []attribute.KeyValue{
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", operation),
		}
		if scenario := logger.Scenario(ctx); scenario != "" {
			attrs = append(attrs, attribute.String("bench.scenario", scenario))
		}
		_, span := dbTracer.Start(ctx, "postgres."+operation,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(attrs...),
		)
		tx.Statement.Settings.Store(gormSpanSetting, span)
	}
}

func afterDB(tx *gorm.DB) {
	if tx.Statement == nil {
		return
	}
	value, ok := tx.Statement.Settings.LoadAndDelete(gormSpanSetting)
	if !ok {
		return
	}
	span, ok := value.(trace.Span)
	if !ok {
		return
	}
	if tx.Statement.SQL.Len() > 0 {
		span.SetAttributes(attribute.String("db.statement", tx.Statement.SQL.String()))
	}
	if tx.Error != nil {
		span.RecordError(tx.Error)
		span.SetStatus(codes.Error, tx.Error.Error())
	}
	span.End()
}
