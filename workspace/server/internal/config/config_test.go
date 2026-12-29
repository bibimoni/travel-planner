package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

const validTestConfig = `
environment: development
server: {port: 8080}
database: {slow_query_threshold: 200ms, max_open_conns: 25, max_idle_conns: 10, conn_max_lifetime: 30m}
users: {search_result_limit: 50, search_query_max_length: 200}
matrix: {login_token_ttl: 55s, request_timeout: 11s, max_attempts: 4, retry_wait: 500ms}
groups: {max_members: 20}
invites: {direct_ttl: 168h, link_ttl: 168h, max_ttl: 720h}
trips: {start_interval: 1m, adjustments: {later_by: 30m, replace_radius_m: 1000, max_alternatives: 5, max_pending: 5, recent: 10, replan_lead: 30m, lighter: {max_stops_per_day: 3, day_start: "09:30", pace: relaxed}}, outline: {max_days: 21, transfers: {flight: {ride_minutes: 45, early_minutes: 90, leave_minutes: 30}, train: {}, coach: {}}, typical: [{between: [A, B], mode: flight, minutes: 90, source: x}], rest_day: {day_start: "10:00", max_stops: 2, radius_m: 2000, max_visit_kcal: 150}}, warnings: {check_interval: 30m, traffic_interval: 5m, traffic_lead: 20m, evening_before: "18:00", late_after: 30m, ignore_delay: 10m, max_minor_per_day: 2, delivery_lease: 1m, retell_after: 30m, outdoor_tag: outdoor, rain: {probability: 60, mm_per_hour: 2.5}, storm: {codes: [95], gust_kmh: 62}, holidays: [{name: "Tết", from: "2027-02-04", to: "2027-02-10", source: x}]}}
auth:
  session_cleanup_interval: 1h
  session_history_retention: 24h
  password_reset_queue: {capacity: 1000, poll_interval: 100ms, max_attempts: 3, visibility_timeout: 30s}
rate_limit: {login: {email_count: 50}, ride_price: {count: 5, window: 25h}}
smtp: {dial_timeout: 10s, io_timeout: 10s}
storage: {avatar_max_bytes: 5242880, avatar_multipart_overhead_bytes: 65536, avatar_output_side: 512, cover_output_side: 1600, avatar_max_axis: 10000, avatar_max_pixels: 25000000, avatar_max_concurrent_decodes: 2, startup_timeout: 15s, retry_interval: 100ms}
requests:
  default_page_size: 20
  max_page_size: 50
  heartbeat_interval: 25s
  faq_path: /config/api/faq.md
plans:
  max_days: 7
  max_plan_count: 3
  suggest_timeout: 60s
  resuggest_timeout: 5m
  history_runs: 20
  queue: {name: plan:solve:queue, results_name: plan:solve:results, processing_name: plan:solve:processing, dead_name: plan:solve:dead, visibility_timeout: 30s, max_attempts: 3, collect_batch: 20, poll_interval: 200ms, block_wait: 1s}
  defaults:
    candidate_size: 60
    day_start_minute: 480
    day_end_minute: 1200
    pace_fatigue_limit: {relaxed: 700}
    travel_mode: walk
    default_destination: Hà Nội
    lodging_vnd: 300000
    meal_credit_kcal: 550
    unknown_hours_open_minute: 480
    unknown_hours_close_minute: 1080
    category_variety_share: 0.25
    place_tags: [{tag: outdoor, categories: [leisure]}]
  worker_config_path: ../../../config/worker/config.yaml
roads: {router_url: http://router:8002, request_timeout: 2m, max_response_bytes: 4194304, block_pairs: 2500, path_workers: 4, radius_m: 100, minimum_reachability: 100}
live:
  traffic: {base_url: http://traffic, timeout: 3s, max_response_bytes: 1048576, max_calls: 600, call_window: 24h, modes: {car: car}, credit: T, credit_url: http://t}
  weather: {base_url: http://weather, timeout: 3s, max_response_bytes: 1048576, max_calls: 4000, call_window: 24h, cell_degrees: 0.1, cache_ttl: 1h, retry_after: 5m, credit: W, credit_url: http://w}
places: {search: {result_limit: 10, query_max_length: 200, embedding_timeout: 5s}}
embedding:
  base_url: http://embedding/v1
  model: BAAI/bge-m3
  dimensions: 1024
  request_timeout: 30s
  max_response_bytes: 4194304
  interpreter: {base_url: http://interpreter/v1, model: test-interpreter, timeout: 30s, max_tokens: 512, max_response_bytes: 1048576, min_tag_weight: 0.1, max_tag_weight: 1.0}
  queue: {name: embedding:queue, processing_name: embedding:processing, dead_name: embedding:dead, capacity: 1000, max_attempts: 3, visibility_timeout: 90s, batch_size: 10, poll_interval: 200ms}
harness: {config_path: ../../../config/harness/config.yaml, claim_wait: 25s, claim_timeout: 60s, liveness_ttl: 60s, queue_lease: 150s, poll_interval: 100ms, timeout: 130s, stream_buffer: 64}
agent:
  run_token_ttl: 150s
  context:
    max_input_tokens: 600
    compact_at_tokens: 400
    keep_recent_tokens: 100
    summary_max_tokens: 50
    min_turns_per_run: 3
    raw_tool_results: 2
    system_prompt_path: ../../../config/harness/SYSTEM.md
    models_path: ../../../config/harness/models.json
notifications:
  send_attempts: 3
  resend_wait: 500ms
  stream_buffer_size: 64
  default_page_size: 20
  max_page_size: 50
  heartbeat_interval: 25s
  email: {poll_interval: 100ms, max_attempts: 3, visibility_timeout: 30s}
cors: {max_age: 12h}
`

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func setProductionSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	t.Setenv("HARMOTREK_REDIS__URL", "redis://x")
	t.Setenv("HARMOTREK_AUTH__ACCESS_TOKEN_SECRET", "strong-token-secret")
	t.Setenv("HARMOTREK_MATRIX__JWT_SECRET", "strong-matrix-jwt-secret")
	t.Setenv("HARMOTREK_MATRIX__REGISTRATION_SECRET", "strong-registration-secret")
	t.Setenv("HARMOTREK_STORAGE__ACCESS_KEY", "strong-storage-key")
	t.Setenv("HARMOTREK_STORAGE__SECRET_KEY", "strong-storage-secret")
	t.Setenv("HARMOTREK_AGENT__RUN_TOKEN_SECRET", "strong-run-token-secret")
	t.Setenv("HARMOTREK_HARNESS__SERVICE_TOKEN", "strong-harness-service-token")
	t.Setenv("HARMOTREK_EMBEDDING__INTERPRETER__API_KEY", "strong-llm-api-key")
}

func TestAppEnvironmentOverridesYAML(t *testing.T) {
	setProductionSecrets(t)
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("HARMOTREK_CORS__ALLOWED_ORIGINS", "https://app.example")
	cfg, err := config.Load(writeYAML(t, validTestConfig), "missing.env")
	require.NoError(t, err)
	assert.Equal(t, "production", cfg.Environment)
	assert.False(t, cfg.IsDevelopment())
}

func TestProductionRejectsMissingOrPlaceholderSecrets(t *testing.T) {
	production := strings.Replace(validTestConfig, "environment: development", "environment: production", 1)
	production = strings.Replace(production, "cors: {max_age: 12h}", "cors: {allowed_origins: [https://app.example], max_age: 12h}", 1)
	for _, tc := range []struct {
		name string
		env  string
	}{
		{name: "database.url", env: "HARMOTREK_DATABASE__URL"},
		{name: "redis.url", env: "HARMOTREK_REDIS__URL"},
		{name: "auth.access_token_secret", env: "HARMOTREK_AUTH__ACCESS_TOKEN_SECRET"},
		{name: "matrix.jwt_secret", env: "HARMOTREK_MATRIX__JWT_SECRET"},
		{name: "matrix.registration_secret", env: "HARMOTREK_MATRIX__REGISTRATION_SECRET"},
		{name: "storage.access_key", env: "HARMOTREK_STORAGE__ACCESS_KEY"},
		{name: "storage.secret_key", env: "HARMOTREK_STORAGE__SECRET_KEY"},
		{name: "agent.run_token_secret", env: "HARMOTREK_AGENT__RUN_TOKEN_SECRET"},
		{name: "harness.service_token", env: "HARMOTREK_HARNESS__SERVICE_TOKEN"},
		{name: "embedding.interpreter.api_key", env: "HARMOTREK_EMBEDDING__INTERPRETER__API_KEY"},
	} {
		for _, value := range []string{"", "change-me"} {
			t.Run(tc.name+" "+value, func(t *testing.T) {
				setProductionSecrets(t)
				t.Setenv(tc.env, value)
				_, err := config.Load(writeYAML(t, production), "missing.env")
				assert.ErrorContains(t, err, tc.name)
			})
		}
	}
}

func TestCORSOrigins(t *testing.T) {
	setProductionSecrets(t)
	production := strings.Replace(validTestConfig, "environment: development", "environment: production", 1)

	t.Run("production without origins is rejected", func(t *testing.T) {
		_, err := config.Load(writeYAML(t, production), "missing.env")
		assert.ErrorContains(t, err, "cors.allowed_origins")
	})

	t.Run("development needs no origins", func(t *testing.T) {
		cfg, err := config.Load(writeYAML(t, validTestConfig), "missing.env")
		require.NoError(t, err)
		assert.True(t, cfg.IsDevelopment())
	})

	t.Run("environment variable splits on commas", func(t *testing.T) {
		t.Setenv("HARMOTREK_CORS__ALLOWED_ORIGINS", "https://a.example,https://b.example")
		cfg, err := config.Load(writeYAML(t, production), "missing.env")
		require.NoError(t, err)
		assert.Equal(t, []string{"https://a.example", "https://b.example"}, cfg.CORS.AllowedOrigins)
	})
}

func TestTunableValidation(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	for _, tc := range []struct {
		name    string
		setting string
	}{
		{name: "database.slow_query_threshold", setting: "slow_query_threshold: 200ms"},
		{name: "database.max_open_conns", setting: "max_open_conns: 25"},
		{name: "database.max_idle_conns", setting: "max_idle_conns: 10"},
		{name: "database.conn_max_lifetime", setting: "conn_max_lifetime: 30m"},
		{name: "matrix.request_timeout", setting: "request_timeout: 11s"},
		{name: "matrix.login_token_ttl", setting: "login_token_ttl: 55s"},
		{name: "matrix.max_attempts", setting: "max_attempts: 4"},
		{name: "matrix.retry_wait", setting: "retry_wait: 500ms"},
		{name: "users.search_result_limit", setting: "search_result_limit: 50"},
		{name: "users.search_query_max_length", setting: "search_query_max_length: 200"},
		{name: "rate_limit.login.email_count", setting: "email_count: 50"},
		{name: "rate_limit.ride_price.count", setting: "count: 5"},
		{name: "rate_limit.ride_price.window", setting: "window: 25h"},
		{name: "auth.session_cleanup_interval", setting: "session_cleanup_interval: 1h"},
		{name: "auth.session_history_retention", setting: "session_history_retention: 24h"},
		{name: "auth.password_reset_queue.capacity", setting: "capacity: 1000"},
		{name: "auth.password_reset_queue.poll_interval", setting: "poll_interval: 100ms"},
		{name: "auth.password_reset_queue.max_attempts", setting: "max_attempts: 3"},
		{name: "auth.password_reset_queue.visibility_timeout", setting: "visibility_timeout: 30s"},
		{name: "storage.avatar_max_bytes", setting: "avatar_max_bytes: 5242880"},
		{name: "storage.avatar_multipart_overhead_bytes", setting: "avatar_multipart_overhead_bytes: 65536"},
		{name: "storage.avatar_output_side", setting: "avatar_output_side: 512"},
		{name: "storage.avatar_max_axis", setting: "avatar_max_axis: 10000"},
		{name: "storage.avatar_max_pixels", setting: "avatar_max_pixels: 25000000"},
		{name: "storage.avatar_max_concurrent_decodes", setting: "avatar_max_concurrent_decodes: 2"},
		{name: "storage.startup_timeout", setting: "startup_timeout: 15s"},
		{name: "storage.retry_interval", setting: "retry_interval: 100ms"},
		{name: "notifications.send_attempts", setting: "send_attempts: 3"},
		{name: "notifications.resend_wait", setting: "resend_wait: 500ms"},
		{name: "notifications.stream_buffer_size", setting: "stream_buffer_size: 64"},
		{name: "notifications.default_page_size", setting: "default_page_size: 20"},
		{name: "notifications.max_page_size", setting: "max_page_size: 50"},
		{name: "notifications.heartbeat_interval", setting: "heartbeat_interval: 25s"},
		{name: "smtp.dial_timeout", setting: "dial_timeout: 10s"},
		{name: "smtp.io_timeout", setting: "io_timeout: 10s"},
		{name: "notifications.email.poll_interval", setting: "poll_interval: 100ms"},
		{name: "notifications.email.max_attempts", setting: "max_attempts: 3"},
		{name: "notifications.email.visibility_timeout", setting: "visibility_timeout: 30s"},
		{name: "cors.max_age", setting: "max_age: 12h"},
		{name: "requests.default_page_size", setting: "default_page_size: 20"},
		{name: "requests.max_page_size", setting: "max_page_size: 50"},
		{name: "requests.heartbeat_interval", setting: "heartbeat_interval: 25s"},
		{name: "harness.claim_wait", setting: "claim_wait: 25s"},
		{name: "harness.claim_timeout", setting: "claim_timeout: 60s"},
		{name: "harness.liveness_ttl", setting: "liveness_ttl: 60s"},
		{name: "harness.queue_lease", setting: "queue_lease: 150s"},
		{name: "harness.poll_interval", setting: "poll_interval: 100ms, timeout: 130s"},
		{name: "harness.timeout", setting: "timeout: 130s"},
		{name: "harness.stream_buffer", setting: "stream_buffer: 64"},
		{name: "agent.run_token_ttl", setting: "run_token_ttl: 150s"},
		{name: "agent.context.max_input_tokens", setting: "max_input_tokens: 600"},
		{name: "agent.context.compact_at_tokens", setting: "compact_at_tokens: 400"},
		{name: "agent.context.keep_recent_tokens", setting: "keep_recent_tokens: 100"},
		{name: "agent.context.summary_max_tokens", setting: "summary_max_tokens: 50"},
		{name: "agent.context.min_turns_per_run", setting: "min_turns_per_run: 3"},
		{name: "plans.max_days", setting: "max_days: 7"},
		{name: "plans.max_plan_count", setting: "max_plan_count: 3"},
		{name: "plans.defaults.candidate_size", setting: "candidate_size: 60"},
		{name: "embedding.dimensions", setting: "dimensions: 1024"},
		{name: "embedding.interpreter.max_tokens", setting: "max_tokens: 512"},
		{name: "embedding.queue.capacity", setting: "capacity: 1000"},
		{name: "embedding.queue.max_attempts", setting: "max_attempts: 3"},
		{name: "embedding.queue.batch_size", setting: "batch_size: 10"},
		{name: "embedding.request_timeout", setting: "request_timeout: 30s"},
		{name: "embedding.queue.visibility_timeout", setting: "visibility_timeout: 90s"},
		{name: "embedding.queue.poll_interval", setting: "poll_interval: 200ms"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := strings.SplitN(tc.setting, ": ", 2)[0] + ": 0"
			position := strings.LastIndex(validTestConfig, tc.setting)
			if strings.HasPrefix(tc.name, "auth.password_reset_queue.") ||
				strings.HasPrefix(tc.name, "requests.") || strings.HasPrefix(tc.name, "harness.") || strings.HasPrefix(tc.name, "agent.") {
				position = strings.Index(validTestConfig, tc.setting)
			}
			if strings.HasPrefix(tc.name, "harness.") && strings.Count(validTestConfig, tc.setting) > 1 {
				position = strings.LastIndex(validTestConfig, tc.setting)
			}
			if strings.HasPrefix(tc.name, "embedding.") {
				start := strings.Index(validTestConfig, "embedding:\n")
				require.GreaterOrEqual(t, start, 0)
				position = start + strings.Index(validTestConfig[start:], tc.setting)
			}
			require.GreaterOrEqual(t, position, 0)
			body := validTestConfig[:position] + invalid + validTestConfig[position+len(tc.setting):]
			_, err := config.Load(writeYAML(t, body), "missing.env")
			assert.ErrorContains(t, err, tc.name+" must be positive")
		})
	}

	t.Run("visibility timeout covers the whole SMTP attempt", func(t *testing.T) {
		position := strings.LastIndex(validTestConfig, "visibility_timeout: 30s")
		require.GreaterOrEqual(t, position, 0)
		body := validTestConfig[:position] + "visibility_timeout: 20s" + validTestConfig[position+len("visibility_timeout: 30s"):]
		_, err := config.Load(writeYAML(t, body), "missing.env")
		assert.ErrorContains(t, err, "notifications.email.visibility_timeout must exceed smtp.dial_timeout + smtp.io_timeout")
	})

	t.Run("run token outlives the Harness run", func(t *testing.T) {
		body := strings.Replace(validTestConfig, "run_token_ttl: 150s", "run_token_ttl: 130s", 1)
		_, err := config.Load(writeYAML(t, body), "missing.env")
		assert.ErrorContains(t, err, "agent.run_token_ttl must exceed harness.timeout")
	})

	t.Run("default page size cannot exceed maximum", func(t *testing.T) {
		body := strings.Replace(validTestConfig, "  default_page_size: 20\n  max_page_size: 50\n  heartbeat_interval: 25s\n  email:",
			"  default_page_size: 51\n  max_page_size: 50\n  heartbeat_interval: 25s\n  email:", 1)
		_, err := config.Load(writeYAML(t, body), "missing.env")
		assert.ErrorContains(t, err, "notifications.default_page_size must not exceed notifications.max_page_size")
	})

	t.Run("request page size cannot exceed its maximum", func(t *testing.T) {
		body := strings.Replace(validTestConfig, "max_page_size: 50\n  heartbeat_interval: 25s\n  faq_path", "max_page_size: 10\n  heartbeat_interval: 25s\n  faq_path", 1)
		_, err := config.Load(writeYAML(t, body), "missing.env")
		assert.ErrorContains(t, err, "requests.default_page_size must not exceed requests.max_page_size")
	})
}

func TestSparsePoolAndLegacyRadiusTunablesAcceptZeroAndRejectNegative(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	withMin := func(value string) string {
		return strings.Replace(validTestConfig, "    category_variety_share: 0.25\n",
			"    category_variety_share: 0.25\n    min_places_per_day: "+value+"\n", 1)
	}
	_, err := config.Load(writeYAML(t, withMin("-1")), "missing.env")
	assert.ErrorContains(t, err, "plans.defaults.min_places_per_day must not be negative")
	cfg, err := config.Load(writeYAML(t, withMin("0")), "missing.env")
	require.NoError(t, err)
	assert.Zero(t, cfg.Plans.Defaults.MinPlacesPerDay, "0 disables the sparse pool note")

	withRadius := func(value string) string {
		return strings.Replace(validTestConfig, "places: {", "places: {legacy_destination_radius_km: "+value+", ", 1)
	}
	_, err = config.Load(writeYAML(t, withRadius("-1")), "missing.env")
	assert.ErrorContains(t, err, "places.legacy_destination_radius_km must not be negative")
	cfg, err = config.Load(writeYAML(t, withRadius("0")), "missing.env")
	require.NoError(t, err)
	assert.Zero(t, cfg.Places.LegacyDestinationRadiusKM, "0 disables the legacy destination assignment")
}

func TestSystemPromptDoesNotHardcodeAServiceArea(t *testing.T) {
	for _, path := range []string{
		"../../../config/harness/SYSTEM.md",
		"../../../config/harness/skills/suggest-itinerary/SKILL.md",
	} {
		body, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(body)
		assert.NotContains(t, text, "quận Hoàn Kiếm", path)
		assert.NotContains(t, text, "am hiểu Hà Nội", path)
	}
}

func TestShippedAgentContextSizingFitsHarnessRunBudget(t *testing.T) {
	setProductionSecrets(t)
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", "../../../config/worker/config.yaml")
	t.Setenv("HARMOTREK_HARNESS__CONFIG_PATH", "../../../config/harness/config.yaml")
	t.Setenv("HARMOTREK_AGENT__CONTEXT__SYSTEM_PROMPT_PATH", "../../../config/harness/SYSTEM.md")
	t.Setenv("HARMOTREK_AGENT__CONTEXT__MODELS_PATH", "../../../config/harness/models.json")
	cfg, err := config.Load("../../../config/api/config.yaml", "missing.env")
	require.NoError(t, err)
	assert.Equal(t, 48000, cfg.Agent.Context.MaxInputTokens)
	assert.Equal(t, 32000, cfg.Agent.Context.CompactAtTokens)
	assert.Equal(t, 8000, cfg.Agent.Context.KeepRecentTokens)
	assert.Equal(t, 4096, cfg.Agent.Context.SummaryMaxTokens)
	assert.Equal(t, 3, cfg.Agent.Context.MinTurnsPerRun)
	require.NoError(t, cfg.LoadAgentContext())
}

// The instance builder must convert đồng with the worker's own money unit, so the operator
// changes one key. A separate plans.defaults value would drift the first time somebody edits
// only one of them, so the shipped API config carries no unit of its own and the API reads
// the worker's file — the same one the worker converts with and the instance builder uses.
func TestMoneyUnitComesFromTheWorkersOwnConfig(t *testing.T) {
	setProductionSecrets(t)
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", "../../../config/worker/config.yaml")
	cfg, err := config.Load("../../../config/api/config.yaml", "missing.env")
	require.NoError(t, err)
	assert.Equal(t, int64(1000), cfg.Plans.WorkerMoneyUnitVND,
		"config/worker/config.yaml solver.money_unit_vnd, read through the shared reader")
	assert.Equal(t, 0.05, cfg.Plans.WorkerMinDiversity,
		"config/worker/config.yaml solver.min_diversity, read through the shared reader")

	// A non-default unit in the worker's file reaches the API unchanged: nothing copies it.
	worker := writeYAML(t, "solver:\n  money_unit_vnd: 2500\n  min_diversity: 0.2\n")
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", worker)
	cfg, err = config.Load("../../../config/api/config.yaml", "missing.env")
	require.NoError(t, err)
	assert.Equal(t, int64(2500), cfg.Plans.WorkerMoneyUnitVND)
	assert.Equal(t, 0.2, cfg.Plans.WorkerMinDiversity)
}

// A missing or unusable worker config stops the API from starting instead of silently
// converting money with a guess.
func TestMoneyUnitRefusesAnUnusableWorkerConfig(t *testing.T) {
	setProductionSecrets(t)
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", writeYAML(t, "solver:\n  method: alns\n"))
	_, err := config.Load("../../../config/api/config.yaml", "missing.env")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "money_unit_vnd")
}

func TestHourlyFactorsCoverTheDayForEveryTravelMode(t *testing.T) {
	withModes := func(factors string) string {
		return strings.Replace(strings.Replace(validTestConfig, "    travel_mode: walk\n", `    travel_mode: walk
    travel_modes: {walk: {speed_kmh: 4.5}}
    travel_activity_codes: {walk: "17190"}
    hourly_factors: `+factors+"\n", 1), "block_pairs: 2500", "block_pairs: 2500, modes: {walk: pedestrian}", 1)
	}
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	_, err := config.Load(writeYAML(t, withModes("{walk: [[0, 540, 1.3], [540, 1440, 1]]}")), "missing.env")
	require.NoError(t, err)
	for name, factors := range map[string]string{
		"no entry": "{car: [[0, 1440, 1]]}", "a gap": "{walk: [[0, 540, 1], [600, 1440, 1]]}",
		"too short": "{walk: [[0, 1200, 1]]}", "zero factor": "{walk: [[0, 1440, 0]]}",
	} {
		_, err := config.Load(writeYAML(t, withModes(factors)), "missing.env")
		assert.ErrorContains(t, err, "hourly_factors", name)
	}
}

func TestFaresNeedASourceADateAndSaneNumbers(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	fares := `plans:
  fares:
    source: https://example.com/prices
    published_on: "2026-07-08"
    destinations: [{name: X, rides: {car: {base_vnd: 28000, per_km_vnd: 9000}}}]
    platform_fee_vnd: {car: [3000, 9000]}
    hourly_factors: {car: [[0, 1440, 1, 1.5]]}
    fuel: {source: https://example.com/fuel, published_on: "2026-12-17", vnd_per_litre: 18044}
    reports: {min_prices: 20, min_factor: 0.5, max_factor: 3}
`
	load := func(fares string) error {
		_, err := config.Load(writeYAML(t, strings.Replace(validTestConfig, "plans:\n", fares, 1)), "missing.env")
		return err
	}
	require.NoError(t, load(fares))
	for name, change := range map[string][2]string{
		"published_on":       {`"2026-07-08"`, `"last year"`},
		"positive prices":    {"28000", "0"},
		"hourly_factors":     {"1, 1.5]", "2, 1.5]"},
		"platform_fee_vnd":   {"[3000, 9000]", "[9000, 3000]"},
		"platform_fee_share": {"    hourly_factors:", "    platform_fee_share: {from: \"2027-02-26\", share: 7}\n    hourly_factors:"},
		"reports":            {"max_factor: 3", "max_factor: 0.4"},
	} {
		assert.ErrorContains(t, load(strings.Replace(fares, change[0], change[1], 1)), name)
	}
}

func TestWarningAndLiveSourceSettings(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	for expected, change := range map[string][2]string{
		"traffic_lead must exceed":      {"traffic_lead: 20m", "traffic_lead: 5m"},
		"trips.warnings.check_interval": {"check_interval: 30m", "check_interval: 0s"},
		"ignore_delay":                  {"ignore_delay: 10m", "ignore_delay: 30m"},
		"evening_before":                {`"18:00"`, `"evening"`},
		"outdoor_tag":                   {"outdoor_tag: outdoor", "outdoor_tag: outside"},
		"trips.warnings.rain":           {"probability: 60", "probability: 160"},
		"trips.warnings.storm":          {"codes: [95]", "codes: []"},
		"holidays[0]":                   {`to: "2027-02-10"`, `to: "2027-02-01"`},
		"live.traffic needs base_url":   {"max_calls: 600", "max_calls: 0"},
		"live.weather needs a positive": {"cache_ttl: 1h", "cache_ttl: 0s"},
		"live.weather needs credit":     {"credit: W,", ""},
	} {
		require.Contains(t, validTestConfig, change[0], "the test must change something")
		_, err := config.Load(writeYAML(t, strings.Replace(validTestConfig, change[0], change[1], 1)), "missing.env")
		assert.ErrorContains(t, err, expected)
	}
	t.Setenv("HARMOTREK_LIVE__TRAFFIC__API_KEY", "from-the-environment")
	cfg, err := config.Load(writeYAML(t, validTestConfig), "missing.env")
	require.NoError(t, err)
	assert.Equal(t, "from-the-environment", cfg.Live.Traffic.APIKey)
}
