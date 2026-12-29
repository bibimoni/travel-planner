// Package config loads the typed application Config with koanf.
//
// Sources, later ones override earlier ones:
//
//  1. config/api/config.yaml  non-secret settings, committed; mounted by Compose, path set with -config
//  2. .env                  secrets for local development, git-ignored (optional)
//  3. environment variables secrets in deployed environments
//
// Variables use the HARMOTREK_ prefix; "__" separates nesting levels:
// HARMOTREK_DATABASE__URL → database.url.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const envPrefix = "HARMOTREK_"

const EnvDevelopment = "development"

type Config struct {
	Environment   string        `koanf:"environment"`
	Log           Log           `koanf:"log"`
	Observability Observability `koanf:"observability"`
	Server        Server        `koanf:"server"`
	Database      Database      `koanf:"database"`
	Redis         Redis         `koanf:"redis"`
	Matrix        Matrix        `koanf:"matrix"`
	Groups        Groups        `koanf:"groups"`
	Invites       Invites       `koanf:"invites"`
	Users         Users         `koanf:"users"`
	Auth          Auth          `koanf:"auth"`
	RateLimit     RateLimit     `koanf:"rate_limit"`
	SMTP          SMTP          `koanf:"smtp"`
	Storage       Storage       `koanf:"storage"`
	Notifications Notifications `koanf:"notifications"`
	Requests      Requests      `koanf:"requests"`
	Trips         Trips         `koanf:"trips"`
	Plans         Plans         `koanf:"plans"`
	Places        Places        `koanf:"places"`
	Roads         Roads         `koanf:"roads"`
	Live          Live          `koanf:"live"`
	Embedding     Embedding     `koanf:"embedding"`
	Harness       Harness       `koanf:"harness"`
	Agent         Agent         `koanf:"agent"`
	CORS          CORS          `koanf:"cors"`
}

type Log struct {
	Level string `koanf:"level"`
}

type Observability struct {
	Enabled      bool    `koanf:"enabled"`
	OTLPEndpoint string  `koanf:"otlp_endpoint"`
	SampleRatio  float64 `koanf:"sample_ratio"`
}

type Server struct {
	Host            string        `koanf:"host"`
	Port            int           `koanf:"port"`
	ReadTimeout     time.Duration `koanf:"read_timeout"`
	WriteTimeout    time.Duration `koanf:"write_timeout"`
	ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
}

type Database struct {
	URL                string        `koanf:"url"` // secret: set HARMOTREK_DATABASE__URL
	SlowQueryThreshold time.Duration `koanf:"slow_query_threshold"`
	MaxOpenConns       int           `koanf:"max_open_conns"`
	MaxIdleConns       int           `koanf:"max_idle_conns"`
	ConnMaxLifetime    time.Duration `koanf:"conn_max_lifetime"`
}

type Redis struct {
	URL string `koanf:"url"` // secret: set HARMOTREK_REDIS__URL
}

type Matrix struct {
	ServerName         string        `koanf:"server_name"`
	BaseURL            string        `koanf:"base_url"`
	JWTSecret          string        `koanf:"jwt_secret"`
	RegistrationSecret string        `koanf:"registration_secret"`
	LoginTokenTTL      time.Duration `koanf:"login_token_ttl"`
	RequestTimeout     time.Duration `koanf:"request_timeout"`
	MaxAttempts        int           `koanf:"max_attempts"`
	RetryWait          time.Duration `koanf:"retry_wait"`
}

type Groups struct {
	MaxMembers int `koanf:"max_members"`
}

type Invites struct {
	DirectTTL time.Duration `koanf:"direct_ttl"`
	LinkTTL   time.Duration `koanf:"link_ttl"`
	MaxTTL    time.Duration `koanf:"max_ttl"`
}

type Users struct {
	SearchResultLimit    int `koanf:"search_result_limit"`
	SearchQueryMaxLength int `koanf:"search_query_max_length"`
}

type Auth struct {
	RegistrationCodeTTL     time.Duration          `koanf:"registration_code_ttl"`
	ResetCodeTTL            time.Duration          `koanf:"reset_code_ttl"`
	AccessTokenTTL          time.Duration          `koanf:"access_token_ttl"`
	RefreshTokenTTL         time.Duration          `koanf:"refresh_token_ttl"`
	RefreshReuseGraceWindow time.Duration          `koanf:"refresh_reuse_grace_window"`
	SessionCleanupInterval  time.Duration          `koanf:"session_cleanup_interval"`
	SessionHistoryRetention time.Duration          `koanf:"session_history_retention"`
	PasswordResetQueue      AuthPasswordResetQueue `koanf:"password_reset_queue"`
	AttemptLimit            int                    `koanf:"attempt_limit"`
	AccessTokenSecret       string                 `koanf:"access_token_secret"` // secret: set HARMOTREK_AUTH__ACCESS_TOKEN_SECRET
}

type RateLimit struct {
	Register       RateLimitRule      `koanf:"register"`
	RegisterVerify RateLimitRule      `koanf:"register_verify"`
	Login          LoginRateLimitRule `koanf:"login"`
	Forgot         RateLimitRule      `koanf:"forgot"`
	Reset          RateLimitRule      `koanf:"reset"`
	// RidePrice is how many ride prices one account may send.
	RidePrice RateLimitRule `koanf:"ride_price"`
}

type RateLimitRule struct {
	Count  int           `koanf:"count"`
	Window time.Duration `koanf:"window"`
}

type AuthPasswordResetQueue struct {
	Capacity          int           `koanf:"capacity"`
	PollInterval      time.Duration `koanf:"poll_interval"`
	MaxAttempts       int           `koanf:"max_attempts"`
	VisibilityTimeout time.Duration `koanf:"visibility_timeout"`
}

type LoginRateLimitRule struct {
	Count      int           `koanf:"count"`
	EmailCount int           `koanf:"email_count"`
	Window     time.Duration `koanf:"window"`
}

type SMTP struct {
	Host        string        `koanf:"host"`
	Port        int           `koanf:"port"`
	From        string        `koanf:"from"`
	DialTimeout time.Duration `koanf:"dial_timeout"`
	IOTimeout   time.Duration `koanf:"io_timeout"`
	Username    string        `koanf:"username"` // secret: set HARMOTREK_SMTP__USERNAME
	Password    string        `koanf:"password"` // secret: set HARMOTREK_SMTP__PASSWORD
}

type Storage struct {
	Endpoint                     string        `koanf:"endpoint"`
	Bucket                       string        `koanf:"bucket"`
	PublicBasePath               string        `koanf:"public_base_path"`
	AvatarMaxBytes               int64         `koanf:"avatar_max_bytes"`
	AvatarMultipartOverheadBytes int64         `koanf:"avatar_multipart_overhead_bytes"`
	AvatarOutputSide             int           `koanf:"avatar_output_side"`
	AvatarMaxAxis                int           `koanf:"avatar_max_axis"`
	AvatarMaxPixels              int64         `koanf:"avatar_max_pixels"`
	AvatarMaxConcurrentDecodes   int           `koanf:"avatar_max_concurrent_decodes"`
	CoverOutputSide              int           `koanf:"cover_output_side"`
	StartupTimeout               time.Duration `koanf:"startup_timeout"`
	RetryInterval                time.Duration `koanf:"retry_interval"`
	AccessKey                    string        `koanf:"access_key"` // secret: set HARMOTREK_STORAGE__ACCESS_KEY
	SecretKey                    string        `koanf:"secret_key"` // secret: set HARMOTREK_STORAGE__SECRET_KEY
}

type Notifications struct {
	BatchSize         int               `koanf:"batch_size"`
	StreamBufferSize  int               `koanf:"stream_buffer_size"`
	DefaultPageSize   int               `koanf:"default_page_size"`
	MaxPageSize       int               `koanf:"max_page_size"`
	HeartbeatInterval time.Duration     `koanf:"heartbeat_interval"`
	SendAttempts      int               `koanf:"send_attempts"`
	ResendWait        time.Duration     `koanf:"resend_wait"`
	Email             NotificationEmail `koanf:"email"`
}

type NotificationEmail struct {
	BatchSize         int           `koanf:"batch_size"`
	RatePerSec        int           `koanf:"rate_per_sec"`
	PollInterval      time.Duration `koanf:"poll_interval"`
	MaxAttempts       int           `koanf:"max_attempts"`
	VisibilityTimeout time.Duration `koanf:"visibility_timeout"`
}

// Requests holds the limits of yêu cầu hệ thống (UC-05-0007).
type Requests struct {
	DefaultPageSize   int           `koanf:"default_page_size"`
	MaxPageSize       int           `koanf:"max_page_size"`
	HeartbeatInterval time.Duration `koanf:"heartbeat_interval"`
	FAQPath           string        `koanf:"faq_path"`
	Tools             []string      `koanf:"tools"`
}

type Trips struct {
	// StartInterval is how often each replica starts the trips whose first day has come.
	StartInterval time.Duration `koanf:"start_interval"`
	Adjustments   Adjustments   `koanf:"adjustments"`
	Outline       Outline       `koanf:"outline"`
	Warnings      Warnings      `koanf:"warnings"`
}

// Warnings says when a running chuyến đi is looked at and what is worth a cảnh báo hành trình.
type Warnings struct {
	// CheckInterval is between two looks at time and weather, TrafficInterval between two looks for a chặng that starts
	// within TrafficLead.
	CheckInterval   time.Duration `koanf:"check_interval"`
	TrafficInterval time.Duration `koanf:"traffic_interval"`
	TrafficLead     time.Duration `koanf:"traffic_lead"`
	// EveningBefore is the time HH:MM from which tomorrow is looked at as well.
	EveningBefore string `koanf:"evening_before"`
	// LateAfter is the delay worth a cảnh báo by itself; one of at most IgnoreDelay changes nothing.
	LateAfter   time.Duration `koanf:"late_after"`
	IgnoreDelay time.Duration `koanf:"ignore_delay"`
	// MaxMinorPerDay bounds the cảnh báo that are not about a booking or a required place.
	MaxMinorPerDay int `koanf:"max_minor_per_day"`
	// RetellAfter is how long an urgent problem is not told again after the lịch trình changed.
	RetellAfter time.Duration `koanf:"retell_after"`
	// DeliveryLease is how long one replica may take to send a cảnh báo before another tries.
	DeliveryLease time.Duration `koanf:"delivery_lease"`
	// OutdoorTag is the tag of plans.defaults.place_tags for which the weather and the dark matter.
	OutdoorTag string     `koanf:"outdoor_tag"`
	Rain       RainRule   `koanf:"rain"`
	Storm      StormRule  `koanf:"storm"`
	Holidays   []Holidays `koanf:"holidays"`
}

// RainRule needs both in one hour.
type RainRule struct {
	Probability float64 `koanf:"probability"`
	MMPerHour   float64 `koanf:"mm_per_hour"`
}

// StormRule needs one of the WMO codes or the gusts.
type StormRule struct {
	Codes   []int   `koanf:"codes"`
	GustKMH float64 `koanf:"gust_kmh"`
}

// Holidays are the days, YYYY-MM-DD, of one public holiday.
type Holidays struct {
	Name   string `koanf:"name"`
	From   string `koanf:"from"`
	To     string `koanf:"to"`
	Source string `koanf:"source"`
}

// Live are the outside sources a running chuyến đi is checked with; without them it goes on with estimates.
type Live struct {
	Traffic LiveTraffic `koanf:"traffic"`
	Weather LiveWeather `koanf:"weather"`
}

// LiveSource is how one outside source is asked, by all replicas together.
type LiveSource struct {
	BaseURL          string        `koanf:"base_url"`
	Timeout          time.Duration `koanf:"timeout"`
	MaxResponseBytes int64         `koanf:"max_response_bytes"`
	MaxCalls         int           `koanf:"max_calls"`
	CallWindow       time.Duration `koanf:"call_window"`
	// Credit and CreditURL are shown wherever its data is.
	Credit    string `koanf:"credit"`
	CreditURL string `koanf:"credit_url"`
}

type LiveTraffic struct {
	LiveSource `koanf:",squash"`
	APIKey     string `koanf:"api_key"` // secret: set HARMOTREK_LIVE__TRAFFIC__API_KEY; empty turns the source off
	// Modes maps a way of travelling to the source's own name; one that is not here is always estimated.
	Modes map[string]string `koanf:"modes"`
}

type LiveWeather struct {
	LiveSource  `koanf:",squash"`
	CellDegrees float64       `koanf:"cell_degrees"`
	CacheTTL    time.Duration `koanf:"cache_ttl"`
	RetryAfter  time.Duration `koanf:"retry_after"`
}

// Outline bounds the khung of a long chuyến đi and says what a transfer between two điểm đến takes.
type Outline struct {
	MaxDays   int                      `koanf:"max_days"`
	Transfers map[string]TransferTimes `koanf:"transfers"`
	// Typical is used only while the nhóm has typed in no times.
	Typical []TypicalTransfer `koanf:"typical"`
	RestDay RestDay           `koanf:"rest_day"`
}

type TransferTimes struct {
	// RideMinutes is the way between a hotel and the airport or station, in either direction.
	RideMinutes int `koanf:"ride_minutes"`
	// EarlyMinutes is how long before departure the nhóm has to be there.
	EarlyMinutes int `koanf:"early_minutes"`
	// LeaveMinutes is the time from arriving to being outside.
	LeaveMinutes int `koanf:"leave_minutes"`
}

type TypicalTransfer struct {
	Between []string `koanf:"between"`
	Mode    string   `koanf:"mode"`
	Minutes int      `koanf:"minutes"`
	Source  string   `koanf:"source"`
}

type RestDay struct {
	DayStart     string  `koanf:"day_start"`
	MaxStops     int     `koanf:"max_stops"`
	RadiusM      int     `koanf:"radius_m"`
	MaxVisitKcal float64 `koanf:"max_visit_kcal"`
}

// Adjustments bounds the đề xuất điều chỉnh: what a member may choose from and how many are kept in view (UC-08-0003).
type Adjustments struct {
	LaterBy         time.Duration `koanf:"later_by"`
	ReplaceRadiusM  int           `koanf:"replace_radius_m"`
	MaxAlternatives int           `koanf:"max_alternatives"`
	// MaxPending bounds the proposals of one member that wait for the Trưởng nhóm.
	MaxPending int `koanf:"max_pending"`
	// Recent is how many applied or expired proposals /live returns besides the pending ones.
	Recent int `koanf:"recent"`
	// ReplanLead is how long after now the first changed chặng of a new rest of the trip leaves.
	ReplanLead time.Duration `koanf:"replan_lead"`
	Lighter    LighterDays   `koanf:"lighter"`
}

// LighterDays are the limits for a member who only says that the rest of the trip should be lighter.
type LighterDays struct {
	MaxStopsPerDay int    `koanf:"max_stops_per_day"`
	DayStart       string `koanf:"day_start"`
	Pace           string `koanf:"pace"`
}

// Plans holds the phương án settings: the solve queue, the collection loop and the
// defaults the instance builder fills in from the solver's research instance.
type Plans struct {
	MaxDays        int           `koanf:"max_days"`
	MaxPlanCount   int           `koanf:"max_plan_count"`
	SuggestTimeout time.Duration `koanf:"suggest_timeout"`
	// HistoryRuns is how many of their latest gợi ý a member can look back at.
	HistoryRuns int `koanf:"history_runs"`
	// ResuggestTimeout bounds the whole gợi ý made again after a member left, messages included.
	ResuggestTimeout time.Duration  `koanf:"resuggest_timeout"`
	Queue            PlanQueue      `koanf:"queue"`
	Defaults         PlanDefaults   `koanf:"defaults"`
	Conditions       PlanConditions `koanf:"conditions"`
	Fares            PlanFares      `koanf:"fares"`
	// WorkerConfigPath is the Rust worker's config.yaml. Its solver.money_unit_vnd is the
	// only money unit in the system; this service reads it instead of keeping a copy.
	WorkerConfigPath string `koanf:"worker_config_path"`
	// WorkerMoneyUnitVND and WorkerMinDiversity are loaded from WorkerConfigPath during Load.
	WorkerMoneyUnitVND int64   `koanf:"-"`
	WorkerMinDiversity float64 `koanf:"-"`
}

type PlanQueue struct {
	Name              string        `koanf:"name"`
	ResultsName       string        `koanf:"results_name"`
	ProcessingName    string        `koanf:"processing_name"`
	DeadName          string        `koanf:"dead_name"`
	VisibilityTimeout time.Duration `koanf:"visibility_timeout"`
	MaxAttempts       int           `koanf:"max_attempts"`
	CollectBatch      int           `koanf:"collect_batch"`
	PollInterval      time.Duration `koanf:"poll_interval"`
	// BlockWait is how long the collector's BLMOVE waits for a result (Redis floors it at 1s).
	BlockWait time.Duration `koanf:"block_wait"`
}

type PlanDefaults struct {
	CandidateSize          int                       `koanf:"candidate_size"`
	TravelMode             string                    `koanf:"travel_mode"`
	DefaultWays            []string                  `koanf:"default_ways"`
	DayStartMinute         int                       `koanf:"day_start_minute"`
	DayEndMinute           int                       `koanf:"day_end_minute"`
	LambdaDay              float64                   `koanf:"lambda_day"`
	LambdaMember           float64                   `koanf:"lambda_member"`
	CostWeightMoney        float64                   `koanf:"cost_weight_money"`
	CostWeightTime         float64                   `koanf:"cost_weight_time"`
	TravelModes            map[string]PlanTravelMode `koanf:"travel_modes"`
	TravelActivityCodes    map[string]string         `koanf:"travel_activity_codes"`
	HourlyFactors          map[string][][3]float64   `koanf:"hourly_factors"`
	PaceFatigueLimit       map[string]float64        `koanf:"pace_fatigue_limit"`
	NeutralFatigueLimit    float64                   `koanf:"neutral_fatigue_limit"`
	PaceMaxStops           map[string]int            `koanf:"pace_max_stops"`
	ValueWeights           PlanValueWeights          `koanf:"value_weights"`
	PlaceTags              []PlanPlaceTagRule        `koanf:"place_tags"`
	DefaultDestination     string                    `koanf:"default_destination"`
	LodgingVND             int64                     `koanf:"lodging_vnd"`
	MealKinds              []string                  `koanf:"meal_kinds"`
	MealCreditKcal         float64                   `koanf:"meal_credit_kcal"`
	UnknownHoursOpenMinute int                       `koanf:"unknown_hours_open_minute"`
	UnknownHoursClose      int                       `koanf:"unknown_hours_close_minute"`
	CategoryVarietyShare   float64                   `koanf:"category_variety_share"`
	MinPlacesPerDay        int                       `koanf:"min_places_per_day"`
}

type PlanTravelMode struct {
	SpeedKMH       float64 `koanf:"speed_kmh"`
	MaxMinutes     float64 `koanf:"max_minutes"`
	Seats          int     `koanf:"seats"`
	Roads          string  `koanf:"roads"`
	LitresPer100KM float64 `koanf:"litres_per_100km"`
}

// PlanFares are the published prices of rides and fuel, each with its source and date, and how far real ones may lie.
type PlanFares struct {
	Source         string                 `koanf:"source"`
	PublishedOn    string                 `koanf:"published_on"`
	BaseKM         float64                `koanf:"base_km"`
	Destinations   []PlanDestinationFares `koanf:"destinations"`
	PlatformFeeVND map[string][2]float64  `koanf:"platform_fee_vnd"`
	// PlatformFeeShare replaces PlatformFeeVND from its day on.
	PlatformFeeShare PlanFeeShare            `koanf:"platform_fee_share"`
	HourlyFactors    map[string][][4]float64 `koanf:"hourly_factors"`
	Fuel             PlanFuel                `koanf:"fuel"`
	Reports          PlanFareReports         `koanf:"reports"`
}

// PlanFeeShare is a platform fee as a share of the fare, on rides from the day From on.
type PlanFeeShare struct {
	From  string  `koanf:"from"`
	Share float64 `koanf:"share"`
}

type PlanDestinationFares struct {
	Name  string                  `koanf:"name"`
	Rides map[string]PlanRideFare `koanf:"rides"`
}

type PlanRideFare struct {
	BaseVND      float64 `koanf:"base_vnd"`
	PerKMVND     float64 `koanf:"per_km_vnd"`
	PerMinuteVND float64 `koanf:"per_minute_vnd"`
}

type PlanFuel struct {
	Source      string  `koanf:"source"`
	PublishedOn string  `koanf:"published_on"`
	VNDPerLitre float64 `koanf:"vnd_per_litre"`
}

// PlanFareReports decides which prices typed in by members are kept, and from how many on they are used.
type PlanFareReports struct {
	MinPrices int     `koanf:"min_prices"`
	MinFactor float64 `koanf:"min_factor"`
	MaxFactor float64 `koanf:"max_factor"`
	// WaitHours is how many hours ahead a cheaper ride is looked for.
	WaitHours int `koanf:"wait_hours"`
}

// Roads is the job that computes road times ahead; the running API reads only Modes (docs/adr/0004).
type Roads struct {
	RouterURL        string        `koanf:"router_url"`
	RequestTimeout   time.Duration `koanf:"request_timeout"`
	MaxResponseBytes int64         `koanf:"max_response_bytes"`
	// BlockPairs is the most pairs one request asks; the router's own limit must not be lower.
	BlockPairs int `koanf:"block_pairs"`
	// PathWorkers is how many paths the job asks at a time.
	PathWorkers int `koanf:"path_workers"`
	// RadiusM and MinimumReachability keep a place off a closed-off lane.
	RadiusM             int `koanf:"radius_m"`
	MinimumReachability int `koanf:"minimum_reachability"`
	// Modes maps each way of travelling to the router's costing model.
	Modes map[string]string `koanf:"modes"`
}

// Places holds the catalog import's rules: which Compendium activities a kind, category or OSM tag picks.
type Places struct {
	ActivityRules             []PlaceActivityRule `koanf:"activity_rules"`
	LegacyDestinationRadiusKM float64             `koanf:"legacy_destination_radius_km"`
	Search                    PlaceSearch         `koanf:"search"`
}

// PlaceSearch bounds the assistant's place search.
type PlaceSearch struct {
	ResultLimit      int           `koanf:"result_limit"`
	QueryMaxLength   int           `koanf:"query_max_length"`
	EmbeddingTimeout time.Duration `koanf:"embedding_timeout"`
}

type PlaceActivityRule struct {
	Categories []string              `koanf:"categories"`
	Kinds      []string              `koanf:"kinds"`
	OSMTags    map[string][]string   `koanf:"osm_tags"`
	Activities []PlaceActivityChoice `koanf:"activities"`
}

type PlaceActivityChoice struct {
	Code         string `koanf:"code"`
	Minutes      int    `koanf:"minutes"`
	NearestMatch bool   `koanf:"nearest_match"`
}

type PlanValueWeights struct {
	Base            float64 `koanf:"base"`
	Similarity      float64 `koanf:"similarity"`
	PreferredFactor float64 `koanf:"preferred_factor"`
}

type PlanPlaceTagRule struct {
	Tag        string              `koanf:"tag"`
	Categories []string            `koanf:"categories"`
	OSMTags    map[string][]string `koanf:"osm_tags"`
}

// Embedding holds the self-hosted vector model, free-text interpreter and job queue.
type Embedding struct {
	WorkerEnabled    bool              `koanf:"worker_enabled"`
	BaseURL          string            `koanf:"base_url"`
	Model            string            `koanf:"model"`
	Dimensions       int               `koanf:"dimensions"`
	APIKey           string            `koanf:"api_key"` // secret: set HARMOTREK_EMBEDDING__API_KEY when required
	RequestTimeout   time.Duration     `koanf:"request_timeout"`
	MaxResponseBytes int64             `koanf:"max_response_bytes"`
	Interpreter      TagInterpreter    `koanf:"interpreter"`
	Queue            EmbeddingJobQueue `koanf:"queue"`
}

type TagInterpreter struct {
	BaseURL          string        `koanf:"base_url"`
	Model            string        `koanf:"model"`
	APIKey           string        `koanf:"api_key"` // secret: set HARMOTREK_EMBEDDING__INTERPRETER__API_KEY
	Timeout          time.Duration `koanf:"timeout"`
	MaxTokens        int           `koanf:"max_tokens"`
	MaxResponseBytes int64         `koanf:"max_response_bytes"`
	MinTagWeight     float64       `koanf:"min_tag_weight"`
	MaxTagWeight     float64       `koanf:"max_tag_weight"`
}

type EmbeddingJobQueue struct {
	Name              string        `koanf:"name"`
	ProcessingName    string        `koanf:"processing_name"`
	DeadName          string        `koanf:"dead_name"`
	Capacity          int           `koanf:"capacity"`
	MaxAttempts       int           `koanf:"max_attempts"`
	VisibilityTimeout time.Duration `koanf:"visibility_timeout"`
	BatchSize         int           `koanf:"batch_size"`
	PollInterval      time.Duration `koanf:"poll_interval"`
}

type PlanConditions struct {
	Effects          map[string]PlanConditionEffectBounds `koanf:"effects"`
	MinFatigueFactor float64                              `koanf:"min_fatigue_factor"`
	MaxExcludedShare float64                              `koanf:"max_excluded_share"`
}

type PlanConditionEffectBounds struct {
	Absolute [2]float64            `koanf:"absolute"`
	Levels   map[string][2]float64 `koanf:"levels"`
}

// Harness is Gin's side of the reverse transport: runs wait in a Redis queue that the
// Harness claims and pushes events back to. Gin never dials into the sandbox.
type Harness struct {
	// ConfigPath locates the mounted Harness config so its run budget has one source.
	ConfigPath string `koanf:"config_path"`
	// ServiceToken authenticates the Harness on the claim route; the claim route is the
	// only one that accepts it.
	ServiceToken string `koanf:"service_token"` // secret: set HARMOTREK_HARNESS__SERVICE_TOKEN
	// ClaimWait is how long one claim long-poll waits before answering nothing.
	ClaimWait time.Duration `koanf:"claim_wait"`
	// ClaimTimeout is how long a request may wait unclaimed before it fails.
	ClaimTimeout time.Duration `koanf:"claim_timeout"`
	// LivenessTTL is how recently a Harness must have polled to count as alive; it
	// decides busy (a Harness polled) from unavailable (none did).
	LivenessTTL time.Duration `koanf:"liveness_ttl"`
	// QueueLease is how long a claimed run stays reserved to one Harness.
	QueueLease   time.Duration `koanf:"queue_lease"`
	PollInterval time.Duration `koanf:"poll_interval"`
	// Timeout bounds a run from claim to its terminal event.
	Timeout time.Duration `koanf:"timeout"`
	// StreamBuffer holds relayed events between the Harness and the browser.
	StreamBuffer int `koanf:"stream_buffer"`
}

// Agent holds the run-token settings; the secret comes from the environment.
type Agent struct {
	RunTokenTTL    time.Duration `koanf:"run_token_ttl"`
	RunTokenSecret string        `koanf:"run_token_secret"` // secret: set HARMOTREK_AGENT__RUN_TOKEN_SECRET
	Context        AgentContext  `koanf:"context"`
}

// AgentContext bounds one fresh run against the selected Pi model's real limits.
type AgentContext struct {
	MaxInputTokens   int    `koanf:"max_input_tokens"`
	CompactAtTokens  int    `koanf:"compact_at_tokens"`
	KeepRecentTokens int    `koanf:"keep_recent_tokens"`
	SummaryMaxTokens int    `koanf:"summary_max_tokens"`
	MinTurnsPerRun   int    `koanf:"min_turns_per_run"`
	RawToolResults   int    `koanf:"raw_tool_results"`
	SystemPromptPath string `koanf:"system_prompt_path"`
	ModelsPath       string `koanf:"models_path"`
	SystemPrompt     string `koanf:"-"`
}

type CORS struct {
	AllowedOrigins []string      `koanf:"allowed_origins"`
	MaxAge         time.Duration `koanf:"max_age"`
}

func (c Config) Addr() string        { return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port) }
func (c Config) IsDevelopment() bool { return c.Environment == EnvDevelopment }

// Load reads configPath (YAML), then envPath (.env, optional), then the process environment.
func Load(configPath, envPath string) (Config, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
		return Config{}, fmt.Errorf("load %s: %w", configPath, err)
	}

	if _, err := os.Stat(envPath); err == nil {
		if err := k.Load(file.Provider(envPath), dotenv.ParserEnvWithValue(envPrefix, ".", envKey)); err != nil {
			return Config{}, fmt.Errorf("load %s: %w", envPath, err)
		}
	}

	if err := k.Load(env.Provider(".", env.Opt{Prefix: envPrefix, TransformFunc: func(key, value string) (string, any) {
		return envKey(key, value)
	}}), nil); err != nil {
		return Config{}, fmt.Errorf("load environment: %w", err)
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if environment := strings.TrimSpace(os.Getenv("APP_ENVIRONMENT")); environment != "" {
		cfg.Environment = environment
	}
	// The money unit is the worker's, read from its own file; the worker and the instance builder share it.
	if cfg.Plans.WorkerConfigPath != "" {
		unit, err := MoneyUnitVND(cfg.Plans.WorkerConfigPath)
		if err != nil {
			return Config{}, err
		}
		cfg.Plans.WorkerMoneyUnitVND = unit
		diversity, err := MinDiversity(cfg.Plans.WorkerConfigPath)
		if err != nil {
			return Config{}, err
		}
		cfg.Plans.WorkerMinDiversity = diversity
	}
	return cfg, cfg.validate()
}

var listKeys = map[string]bool{"cors.allowed_origins": true, "requests.tools": true}

// envKey maps HARMOTREK_DATABASE__URL → database.url.
func envKey(key, value string) (string, any) {
	key = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(key, envPrefix)), "__", ".")
	if listKeys[key] {
		return key, strings.Split(value, ",")
	}
	return key, value
}

func (c Config) validate() error {
	var errs []error
	errs = append(errs, validateAgentContext(c.Agent.Context))
	if c.Database.URL == "" {
		errs = append(errs, errors.New("database.url is empty: set HARMOTREK_DATABASE__URL in .env or the environment"))
	}
	if !c.IsDevelopment() {
		if len(c.CORS.AllowedOrigins) == 0 {
			errs = append(errs, errors.New("cors.allowed_origins is empty: list the web app origins (every origin is allowed only in development)"))
		}
		for name, value := range map[string]string{
			"database.url": c.Database.URL, "redis.url": c.Redis.URL,
			"auth.access_token_secret":   c.Auth.AccessTokenSecret,
			"matrix.jwt_secret":          c.Matrix.JWTSecret,
			"matrix.registration_secret": c.Matrix.RegistrationSecret,
			"agent.run_token_secret":     c.Agent.RunTokenSecret,
			"storage.access_key":         c.Storage.AccessKey, "storage.secret_key": c.Storage.SecretKey,
			"embedding.interpreter.api_key": c.Embedding.Interpreter.APIKey,
		} {
			if secretMissing(value) {
				errs = append(errs, fmt.Errorf("%s is missing or still uses the change-me placeholder", name))
			}
		}
		if c.SMTP.Username != "" && secretMissing(c.SMTP.Password) {
			errs = append(errs, errors.New("smtp.password is required when smtp.username is set"))
		}
	}
	for name, value := range map[string]int{
		"server.port":                                 c.Server.Port,
		"users.search_result_limit":                   c.Users.SearchResultLimit,
		"matrix.max_attempts":                         c.Matrix.MaxAttempts,
		"groups.max_members":                          c.Groups.MaxMembers,
		"users.search_query_max_length":               c.Users.SearchQueryMaxLength,
		"auth.password_reset_queue.capacity":          c.Auth.PasswordResetQueue.Capacity,
		"auth.password_reset_queue.max_attempts":      c.Auth.PasswordResetQueue.MaxAttempts,
		"rate_limit.login.email_count":                c.RateLimit.Login.EmailCount,
		"rate_limit.ride_price.count":                 c.RateLimit.RidePrice.Count,
		"database.max_open_conns":                     c.Database.MaxOpenConns,
		"database.max_idle_conns":                     c.Database.MaxIdleConns,
		"storage.avatar_output_side":                  c.Storage.AvatarOutputSide,
		"storage.avatar_max_axis":                     c.Storage.AvatarMaxAxis,
		"storage.cover_output_side":                   c.Storage.CoverOutputSide,
		"storage.avatar_max_concurrent_decodes":       c.Storage.AvatarMaxConcurrentDecodes,
		"notifications.default_page_size":             c.Notifications.DefaultPageSize,
		"notifications.stream_buffer_size":            c.Notifications.StreamBufferSize,
		"notifications.max_page_size":                 c.Notifications.MaxPageSize,
		"notifications.send_attempts":                 c.Notifications.SendAttempts,
		"plans.history_runs":                          c.Plans.HistoryRuns,
		"notifications.email.max_attempts":            c.Notifications.Email.MaxAttempts,
		"requests.default_page_size":                  c.Requests.DefaultPageSize,
		"requests.max_page_size":                      c.Requests.MaxPageSize,
		"harness.stream_buffer":                       c.Harness.StreamBuffer,
		"plans.max_days":                              c.Plans.MaxDays,
		"roads.block_pairs":                           c.Roads.BlockPairs,
		"roads.path_workers":                          c.Roads.PathWorkers,
		"roads.radius_m":                              c.Roads.RadiusM,
		"roads.minimum_reachability":                  c.Roads.MinimumReachability,
		"places.search.result_limit":                  c.Places.Search.ResultLimit,
		"places.search.query_max_length":              c.Places.Search.QueryMaxLength,
		"plans.max_plan_count":                        c.Plans.MaxPlanCount,
		"trips.adjustments.replace_radius_m":          c.Trips.Adjustments.ReplaceRadiusM,
		"trips.adjustments.max_alternatives":          c.Trips.Adjustments.MaxAlternatives,
		"trips.adjustments.max_pending":               c.Trips.Adjustments.MaxPending,
		"trips.adjustments.recent":                    c.Trips.Adjustments.Recent,
		"trips.adjustments.lighter.max_stops_per_day": c.Trips.Adjustments.Lighter.MaxStopsPerDay,
		"plans.queue.max_attempts":                    c.Plans.Queue.MaxAttempts,
		"plans.queue.collect_batch":                   c.Plans.Queue.CollectBatch,
		"plans.defaults.candidate_size":               c.Plans.Defaults.CandidateSize,
		"plans.defaults.lodging_vnd":                  int(c.Plans.Defaults.LodgingVND),
		"embedding.dimensions":                        c.Embedding.Dimensions,
		"embedding.interpreter.max_tokens":            c.Embedding.Interpreter.MaxTokens,
		"embedding.queue.capacity":                    c.Embedding.Queue.Capacity,
		"embedding.queue.max_attempts":                c.Embedding.Queue.MaxAttempts,
		"embedding.queue.batch_size":                  c.Embedding.Queue.BatchSize,
	} {
		if value <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}
	if c.Observability.SampleRatio < 0 || c.Observability.SampleRatio > 1 {
		errs = append(errs, errors.New("observability.sample_ratio must be between 0 and 1"))
	}
	if c.Observability.Enabled && strings.TrimSpace(c.Observability.OTLPEndpoint) == "" {
		errs = append(errs, errors.New("observability.otlp_endpoint is required when observability.enabled is true"))
	}
	for name, value := range map[string]int64{
		"storage.avatar_max_bytes":                 c.Storage.AvatarMaxBytes,
		"storage.avatar_multipart_overhead_bytes":  c.Storage.AvatarMultipartOverheadBytes,
		"storage.avatar_max_pixels":                c.Storage.AvatarMaxPixels,
		"roads.max_response_bytes":                 c.Roads.MaxResponseBytes,
		"embedding.max_response_bytes":             c.Embedding.MaxResponseBytes,
		"embedding.interpreter.max_response_bytes": c.Embedding.Interpreter.MaxResponseBytes,
	} {
		if value <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}
	for name, value := range map[string]time.Duration{
		"matrix.login_token_ttl":                       c.Matrix.LoginTokenTTL,
		"matrix.request_timeout":                       c.Matrix.RequestTimeout,
		"matrix.retry_wait":                            c.Matrix.RetryWait,
		"database.slow_query_threshold":                c.Database.SlowQueryThreshold,
		"database.conn_max_lifetime":                   c.Database.ConnMaxLifetime,
		"auth.session_cleanup_interval":                c.Auth.SessionCleanupInterval,
		"rate_limit.ride_price.window":                 c.RateLimit.RidePrice.Window,
		"auth.session_history_retention":               c.Auth.SessionHistoryRetention,
		"auth.password_reset_queue.poll_interval":      c.Auth.PasswordResetQueue.PollInterval,
		"auth.password_reset_queue.visibility_timeout": c.Auth.PasswordResetQueue.VisibilityTimeout,
		"storage.startup_timeout":                      c.Storage.StartupTimeout,
		"storage.retry_interval":                       c.Storage.RetryInterval,
		"smtp.dial_timeout":                            c.SMTP.DialTimeout,
		"invites.direct_ttl":                           c.Invites.DirectTTL,
		"invites.link_ttl":                             c.Invites.LinkTTL,
		"invites.max_ttl":                              c.Invites.MaxTTL,
		"smtp.io_timeout":                              c.SMTP.IOTimeout,
		"notifications.heartbeat_interval":             c.Notifications.HeartbeatInterval,
		"notifications.resend_wait":                    c.Notifications.ResendWait,
		"notifications.email.poll_interval":            c.Notifications.Email.PollInterval,
		"notifications.email.visibility_timeout":       c.Notifications.Email.VisibilityTimeout,
		"cors.max_age":                                 c.CORS.MaxAge,
		"requests.heartbeat_interval":                  c.Requests.HeartbeatInterval,
		"harness.timeout":                              c.Harness.Timeout,
		"harness.claim_wait":                           c.Harness.ClaimWait,
		"harness.claim_timeout":                        c.Harness.ClaimTimeout,
		"harness.liveness_ttl":                         c.Harness.LivenessTTL,
		"harness.queue_lease":                          c.Harness.QueueLease,
		"harness.poll_interval":                        c.Harness.PollInterval,
		"agent.run_token_ttl":                          c.Agent.RunTokenTTL,
		"trips.start_interval":                         c.Trips.StartInterval,
		"trips.adjustments.later_by":                   c.Trips.Adjustments.LaterBy,
		"trips.adjustments.replan_lead":                c.Trips.Adjustments.ReplanLead,
		"plans.suggest_timeout":                        c.Plans.SuggestTimeout,
		"roads.request_timeout":                        c.Roads.RequestTimeout,
		"plans.resuggest_timeout":                      c.Plans.ResuggestTimeout,
		"plans.queue.visibility_timeout":               c.Plans.Queue.VisibilityTimeout,
		"plans.queue.poll_interval":                    c.Plans.Queue.PollInterval,
		"plans.queue.block_wait":                       c.Plans.Queue.BlockWait,
		"embedding.request_timeout":                    c.Embedding.RequestTimeout,
		"places.search.embedding_timeout":              c.Places.Search.EmbeddingTimeout,
		"embedding.interpreter.timeout":                c.Embedding.Interpreter.Timeout,
		"embedding.queue.visibility_timeout":           c.Embedding.Queue.VisibilityTimeout,
		"embedding.queue.poll_interval":                c.Embedding.Queue.PollInterval,
	} {
		if value <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}
	if c.Auth.PasswordResetQueue.VisibilityTimeout > 0 && c.Auth.PasswordResetQueue.VisibilityTimeout <= c.SMTP.DialTimeout+c.SMTP.IOTimeout {
		errs = append(errs, errors.New("auth.password_reset_queue.visibility_timeout must exceed smtp.dial_timeout + smtp.io_timeout"))
	}
	if c.Notifications.Email.VisibilityTimeout > 0 && c.Notifications.Email.VisibilityTimeout <= c.SMTP.DialTimeout+c.SMTP.IOTimeout {
		errs = append(errs, errors.New("notifications.email.visibility_timeout must exceed smtp.dial_timeout + smtp.io_timeout"))
	}
	if c.Agent.RunTokenTTL > 0 && c.Agent.RunTokenTTL <= c.Harness.Timeout {
		errs = append(errs, errors.New("agent.run_token_ttl must exceed harness.timeout so a run's token outlives the run"))
	}
	if c.Harness.ClaimWait > 0 && c.Harness.ClaimTimeout > 0 && c.Harness.ClaimTimeout <= c.Harness.ClaimWait {
		errs = append(errs, errors.New("harness.claim_timeout must exceed harness.claim_wait so a request is not failed while a claim is still waiting"))
	}
	if c.Harness.QueueLease > 0 && c.Harness.Timeout > 0 && c.Harness.QueueLease <= c.Harness.Timeout {
		// A shorter lease would hand the same run to a second Harness while the first runs it.
		errs = append(errs, errors.New("harness.queue_lease must exceed harness.timeout"))
	}
	if c.Notifications.DefaultPageSize > c.Notifications.MaxPageSize {
		errs = append(errs, errors.New("notifications.default_page_size must not exceed notifications.max_page_size"))
	}
	if c.Requests.DefaultPageSize > c.Requests.MaxPageSize {
		errs = append(errs, errors.New("requests.default_page_size must not exceed requests.max_page_size"))
	}
	if strings.TrimSpace(c.Requests.FAQPath) == "" {
		errs = append(errs, errors.New("requests.faq_path is empty"))
	}
	// pgvector's column width is a schema fact; changing dimensions requires a new migration.
	if c.Plans.Defaults.ValueWeights.Similarity < 0 {
		errs = append(errs, errors.New("plans.defaults.value_weights.similarity must not be negative"))
	}
	if c.Embedding.Dimensions != 0 && c.Embedding.Dimensions != 1024 {
		errs = append(errs, errors.New("embedding.dimensions must be 1024 to match migration 000011"))
	}
	if c.Embedding.Interpreter.MinTagWeight <= 0 || c.Embedding.Interpreter.MaxTagWeight < c.Embedding.Interpreter.MinTagWeight {
		errs = append(errs, errors.New("embedding.interpreter tag weights must satisfy 0 < min_tag_weight <= max_tag_weight"))
	}
	if c.Embedding.Queue.BatchSize > c.Embedding.Queue.Capacity {
		errs = append(errs, errors.New("embedding.queue.batch_size must not exceed embedding.queue.capacity"))
	}
	if c.Plans.Defaults.UnknownHoursOpenMinute < 0 || c.Plans.Defaults.UnknownHoursClose > 1440 ||
		c.Plans.Defaults.UnknownHoursOpenMinute >= c.Plans.Defaults.UnknownHoursClose {
		errs = append(errs, errors.New("plans.defaults.unknown_hours_open_minute/close_minute must satisfy 0 <= open < close <= 1440"))
	}
	if c.Plans.Defaults.MealCreditKcal <= 0 {
		errs = append(errs, errors.New("plans.defaults.meal_credit_kcal must be positive"))
	}
	if c.Plans.Defaults.CategoryVarietyShare < 0 || c.Plans.Defaults.CategoryVarietyShare > 1 {
		errs = append(errs, errors.New("plans.defaults.category_variety_share must be between 0 and 1"))
	}
	if c.Plans.Defaults.MinPlacesPerDay < 0 {
		errs = append(errs, errors.New("plans.defaults.min_places_per_day must not be negative"))
	}
	for mode, code := range c.Plans.Defaults.TravelActivityCodes {
		if len(code) != 5 || strings.Trim(code, "0123456789") != "" {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_activity_codes.%s must be a five-digit Compendium code", mode))
		}
	}
	lighter := c.Trips.Adjustments.Lighter
	if start, err := time.Parse("15:04", lighter.DayStart); err != nil ||
		start.Hour()*60+start.Minute() < c.Plans.Defaults.DayStartMinute || start.Hour()*60+start.Minute() >= c.Plans.Defaults.DayEndMinute {
		errs = append(errs, errors.New("trips.adjustments.lighter.day_start must be a time HH:MM inside the day of plans.defaults"))
	}
	for pace, most := range c.Plans.Defaults.PaceMaxStops {
		if _, ok := c.Plans.Defaults.PaceFatigueLimit[pace]; !ok || most < 1 {
			errs = append(errs, fmt.Errorf("plans.defaults.pace_max_stops.%s must be at least 1 and a pace of pace_fatigue_limit", pace))
		}
	}
	if _, ok := c.Plans.Defaults.PaceFatigueLimit[lighter.Pace]; !ok {
		errs = append(errs, errors.New("trips.adjustments.lighter.pace must be in plans.defaults.pace_fatigue_limit"))
	}
	errs = append(errs, c.Trips.Outline.validate(c.Plans)...)
	errs = append(errs, c.Trips.Warnings.validate(c.Plans)...)
	errs = append(errs, c.Live.validate()...)
	if !c.IsDevelopment() && secretMissing(c.Live.Traffic.APIKey) && c.Live.Traffic.APIKey != "" {
		errs = append(errs, errors.New("live.traffic.api_key uses the change-me placeholder"))
	}
	for _, way := range c.Plans.Defaults.DefaultWays {
		if _, ok := c.Plans.Defaults.TravelModes[way]; !ok {
			errs = append(errs, fmt.Errorf("plans.defaults.default_ways names %s, which is not in travel_modes", way))
		}
	}
	errs = append(errs, c.Plans.Fares.validate()...)
	for name, travel := range c.Plans.Defaults.TravelModes {
		if travel.SpeedKMH <= 0 || travel.MaxMinutes < 0 || travel.Seats < 0 || travel.LitresPer100KM < 0 {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_modes.%s needs a positive speed_kmh and no negative value", name))
		}
		if travel.LitresPer100KM > 0 && c.Plans.Fares.Fuel.VNDPerLitre <= 0 {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_modes.%s burns fuel, so plans.fares.fuel.vnd_per_litre must be positive", name))
		}
		mode := cmp.Or(travel.Roads, name)
		if _, ok := c.Plans.Defaults.TravelActivityCodes[mode]; !ok {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_modes.%s has no travel_activity_codes entry", mode))
		}
		if _, ok := c.Plans.Defaults.HourlyFactors[mode]; !ok {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_modes.%s has no hourly_factors entry", mode))
		}
		if c.Roads.Modes[mode] == "" {
			errs = append(errs, fmt.Errorf("plans.defaults.travel_modes.%s has no roads.modes entry", mode))
		}
	}
	for mode, factors := range c.Plans.Defaults.HourlyFactors {
		if !coversTheDay(factors) {
			errs = append(errs, fmt.Errorf("plans.defaults.hourly_factors.%s must be [from, to, factor] rows that follow each other from 0 to 1440 with positive factors", mode))
		}
	}
	if c.Places.LegacyDestinationRadiusKM < 0 {
		errs = append(errs, errors.New("places.legacy_destination_radius_km must not be negative"))
	}
	for index, rule := range c.Places.ActivityRules {
		if len(rule.Activities) == 0 {
			errs = append(errs, fmt.Errorf("places.activity_rules[%d] has no activities", index))
		}
		for choiceIndex, choice := range rule.Activities {
			if len(choice.Code) != 5 || strings.Trim(choice.Code, "0123456789") != "" {
				errs = append(errs, fmt.Errorf("places.activity_rules[%d].activities[%d].code must be a five-digit Compendium code", index, choiceIndex))
			}
			if choice.Minutes <= 0 {
				errs = append(errs, fmt.Errorf("places.activity_rules[%d].activities[%d].minutes must be positive", index, choiceIndex))
			}
		}
	}
	if c.Embedding.Queue.VisibilityTimeout > 0 && c.Embedding.Queue.VisibilityTimeout <= c.Embedding.RequestTimeout+c.Embedding.Interpreter.Timeout {
		errs = append(errs, errors.New("embedding.queue.visibility_timeout must exceed embedding.request_timeout + embedding.interpreter.timeout"))
	}
	if !c.IsDevelopment() && secretMissing(c.Harness.ServiceToken) {
		errs = append(errs, errors.New("harness.service_token is missing or still uses the change-me placeholder"))
	}
	if !c.IsDevelopment() && secretMissing(c.Embedding.APIKey) && c.Embedding.APIKey != "" {
		errs = append(errs, errors.New("embedding.api_key uses the change-me placeholder"))
	}
	for name, value := range map[string]string{
		"plans.queue.name": c.Plans.Queue.Name, "plans.queue.results_name": c.Plans.Queue.ResultsName,
		"plans.queue.processing_name": c.Plans.Queue.ProcessingName, "plans.queue.dead_name": c.Plans.Queue.DeadName,
		"plans.defaults.travel_mode":         c.Plans.Defaults.TravelMode,
		"plans.defaults.default_destination": c.Plans.Defaults.DefaultDestination,
		"plans.worker_config_path":           c.Plans.WorkerConfigPath,
		"roads.router_url":                   c.Roads.RouterURL,
		"harness.config_path":                c.Harness.ConfigPath,
		"embedding.base_url":                 c.Embedding.BaseURL,
		"embedding.model":                    c.Embedding.Model,
		"embedding.interpreter.base_url":     c.Embedding.Interpreter.BaseURL,
		"embedding.interpreter.model":        c.Embedding.Interpreter.Model,
		"embedding.queue.name":               c.Embedding.Queue.Name,
		"embedding.queue.processing_name":    c.Embedding.Queue.ProcessingName,
		"embedding.queue.dead_name":          c.Embedding.Queue.DeadName,
	} {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s is empty", name))
		}
	}
	return errors.Join(errs...)
}

// coversTheDay checks that every minute of the day has exactly one hourly factor.
func coversTheDay(factors [][3]float64) bool {
	next := 0.0
	for _, row := range factors {
		if row[0] != next || row[1] <= row[0] || row[2] <= 0 {
			return false
		}
		next = row[1]
	}
	return next == 24*60
}

// validate accepts no fares at all: then nobody is offered a ride.
func (f PlanFares) validate() (errs []error) {
	if len(f.Destinations) == 0 {
		return nil
	}
	refuse := func(format string, args ...any) { errs = append(errs, fmt.Errorf("plans.fares."+format, args...)) }
	for name, source := range map[string][2]string{"": {f.Source, f.PublishedOn}, "fuel.": {f.Fuel.Source, f.Fuel.PublishedOn}} {
		if _, err := time.Parse(time.DateOnly, source[1]); err != nil || source[0] == "" {
			refuse("%ssource and published_on must say where the price is from and since when (YYYY-MM-DD)", name)
		}
	}
	if share := f.PlatformFeeShare; share != (PlanFeeShare{}) {
		if _, err := time.Parse(time.DateOnly, share.From); err != nil || share.Share <= 0 || share.Share >= 1 {
			refuse("platform_fee_share needs from (YYYY-MM-DD) and 0 < share < 1")
		}
	}
	if f.BaseKM < 0 {
		refuse("base_km must not be negative")
	}
	for _, destination := range f.Destinations {
		for mode, fare := range destination.Rides {
			if fare.BaseVND <= 0 || fare.PerKMVND <= 0 || fare.PerMinuteVND < 0 {
				refuse("destinations %s %s needs positive prices", destination.Name, mode)
			}
			low, high := make([][3]float64, 0, len(f.HourlyFactors[mode])), true
			for _, row := range f.HourlyFactors[mode] {
				low, high = append(low, [3]float64{row[0], row[1], row[2]}), high && row[3] >= row[2]
			}
			if !coversTheDay(low) || !high {
				refuse("hourly_factors.%s must be [from, to, low, high] rows from 0 to 1440 with 0 < low <= high", mode)
			}
			if fee := f.PlatformFeeVND[mode]; fee[0] < 0 || fee[1] < fee[0] {
				refuse("platform_fee_vnd.%s must be [lowest, highest]", mode)
			}
		}
	}
	if f.Reports.WaitHours < 0 {
		refuse("reports.wait_hours must not be negative")
	}
	if f.Reports.MinPrices <= 0 || f.Reports.MinFactor <= 0 || f.Reports.MaxFactor <= f.Reports.MinFactor {
		refuse("reports needs a positive min_prices and 0 < min_factor < max_factor")
	}
	return errs
}

func secretMissing(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return value == "" || value == "change-me" || value == "changeme"
}

func (o Outline) validate(plans Plans) []error {
	var errs []error
	if o.MaxDays < plans.MaxDays {
		errs = append(errs, errors.New("trips.outline.max_days must be at least plans.max_days"))
	}
	for _, mode := range []string{"flight", "train", "coach"} {
		times, ok := o.Transfers[mode]
		if !ok || times.RideMinutes < 0 || times.EarlyMinutes < 0 || times.LeaveMinutes < 0 {
			errs = append(errs, fmt.Errorf("trips.outline.transfers.%s is required and must not be negative", mode))
		}
	}
	for index, typical := range o.Typical {
		if _, ok := o.Transfers[typical.Mode]; !ok || len(typical.Between) != 2 || typical.Minutes <= 0 || strings.TrimSpace(typical.Source) == "" {
			errs = append(errs, fmt.Errorf("trips.outline.typical[%d] needs two điểm đến, a known mode, positive minutes and a source", index))
		}
	}
	if start, err := time.Parse("15:04", o.RestDay.DayStart); err != nil ||
		start.Hour()*60+start.Minute() < plans.Defaults.DayStartMinute || start.Hour()*60+start.Minute() >= plans.Defaults.DayEndMinute {
		errs = append(errs, errors.New("trips.outline.rest_day.day_start must be a time HH:MM inside the day of plans.defaults"))
	}
	if o.RestDay.MaxStops < 1 || o.RestDay.RadiusM < 1 || o.RestDay.MaxVisitKcal <= 0 {
		errs = append(errs, errors.New("trips.outline.rest_day needs a positive max_stops, radius_m and max_visit_kcal"))
	}
	return errs
}

func (w Warnings) validate(plans Plans) (errs []error) {
	for name, value := range map[string]time.Duration{
		"check_interval": w.CheckInterval, "traffic_interval": w.TrafficInterval, "late_after": w.LateAfter, "delivery_lease": w.DeliveryLease,
		"retell_after": w.RetellAfter,
	} {
		if value <= 0 {
			errs = append(errs, fmt.Errorf("trips.warnings.%s must be positive", name))
		}
	}
	if w.TrafficLead <= w.TrafficInterval {
		errs = append(errs, errors.New("trips.warnings.traffic_lead must exceed traffic_interval, or a chặng can start between two looks"))
	}
	if w.IgnoreDelay < 0 || w.IgnoreDelay >= w.LateAfter {
		errs = append(errs, errors.New("trips.warnings.ignore_delay must not be negative and must be below late_after"))
	}
	if _, err := time.Parse("15:04", w.EveningBefore); err != nil {
		errs = append(errs, errors.New("trips.warnings.evening_before must be a time HH:MM"))
	}
	if w.MaxMinorPerDay < 0 {
		errs = append(errs, errors.New("trips.warnings.max_minor_per_day must not be negative"))
	}
	if !slices.ContainsFunc(plans.Defaults.PlaceTags, func(rule PlanPlaceTagRule) bool { return rule.Tag == w.OutdoorTag }) {
		errs = append(errs, errors.New("trips.warnings.outdoor_tag must be a tag of plans.defaults.place_tags"))
	}
	if w.Rain.Probability <= 0 || w.Rain.Probability > 100 || w.Rain.MMPerHour <= 0 {
		errs = append(errs, errors.New("trips.warnings.rain needs a probability up to 100 and a positive mm_per_hour"))
	}
	if len(w.Storm.Codes) == 0 || w.Storm.GustKMH <= 0 {
		errs = append(errs, errors.New("trips.warnings.storm needs codes and a positive gust_kmh"))
	}
	for index, holiday := range w.Holidays {
		from, fromErr := time.Parse(time.DateOnly, holiday.From)
		to, toErr := time.Parse(time.DateOnly, holiday.To)
		if fromErr != nil || toErr != nil || to.Before(from) || holiday.Name == "" || holiday.Source == "" {
			errs = append(errs, fmt.Errorf("trips.warnings.holidays[%d] needs a name, a source and dates YYYY-MM-DD in order", index))
		}
	}
	return errs
}

func (l Live) validate() (errs []error) {
	for name, source := range map[string]LiveSource{"traffic": l.Traffic.LiveSource, "weather": l.Weather.LiveSource} {
		if source.BaseURL == "" || source.Timeout <= 0 || source.MaxResponseBytes <= 0 || source.MaxCalls <= 0 || source.CallWindow <= 0 {
			errs = append(errs, fmt.Errorf("live.%s needs base_url and a positive timeout, max_response_bytes, max_calls and call_window", name))
		}
		if source.Credit == "" || source.CreditURL == "" {
			errs = append(errs, fmt.Errorf("live.%s needs credit and credit_url: its terms ask for them", name))
		}
	}
	if len(l.Traffic.Modes) == 0 {
		errs = append(errs, errors.New("live.traffic.modes is empty"))
	}
	if l.Weather.CellDegrees <= 0 || l.Weather.CacheTTL <= 0 || l.Weather.RetryAfter <= 0 {
		errs = append(errs, errors.New("live.weather needs a positive cell_degrees, cache_ttl and retry_after"))
	}
	return errs
}
