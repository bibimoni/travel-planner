# Module DAG

```mermaid
graph LR
  subgraph service
    UserService
    AuthService
    SessionService
    PreferenceService
    EmbeddingService
    FriendService
    TripService
    MemberService
    InviteService
    ChatService
    MessageService
    SystemRequestService
    HarnessService
    RunTokenService
    FAQService
    NotificationService
    RequirementService
    PollService
    PlaceService
    PlanService
    PlanParameterService
    AdjustmentService
    OutlineService
    RoadService
    FareService
    WarningService
    ReferenceTripService
    LedgerService
    AuditService
  end

  subgraph adapters
    SolveQueue
    EmbeddingQueue
    TrafficSource
    WeatherSource
    RoadRouter
  end

  subgraph middleware
    Authenticate
    RequireTripRole
    RequireAdmin
    RequireMember
    RequireServiceToken
    RequireRunToken
    RequireRunTool
  end

  AuthService --> Authenticate
  SessionService --> Authenticate
  UserService --> Authenticate
  MemberService --> RequireTripRole
  MemberService --> RequireMember
  RunTokenService --> RequireRunToken
  RunTokenService --> RequireRunTool

  AuthService --> AuthUC
  SessionService --> AuthUC
  UserService --> AuthUC
  ChatService --> AuthUC

  UserService --> UserUC
  PreferenceService --> UserUC
  ChatService --> UserUC

  FriendService --> FriendUC
  UserService --> FriendUC
  NotificationService --> FriendUC

  TripService --> GroupUC
  MemberService --> GroupUC
  ChatService --> GroupUC
  NotificationService --> GroupUC
  PlaceService --> GroupUC

  InviteService --> InviteUC
  MemberService --> InviteUC
  FriendService --> InviteUC
  UserService --> InviteUC
  NotificationService --> InviteUC
  TripService --> InviteUC
  ChatService --> InviteUC

  TripService --> TripUC
  MemberService --> TripUC
  ChatService --> TripUC
  InviteService --> TripUC
  NotificationService --> TripUC
  CoverService --> TripUC
  PlaceService --> TripUC
  CoverService --> GroupUC
  CoverService --> UploadUC

  ChatService --> MatrixUC
  TripService --> MatrixUC
  UserService --> MatrixUC
  MemberService --> MatrixUC

  ChatService --> RoomReconciler
  TripService --> RoomReconciler
  MemberService --> RoomReconciler

  MessageService --> MessageUC
  ChatService --> MessageUC

  RequirementService --> RequirementUC
  TripService --> RequirementUC
  PreferenceService --> RequirementUC
  PlaceService --> RequirementUC
  MemberService --> RequirementUC
  ChatService --> RequirementUC
  MessageService --> RequirementUC
  EmbeddingQueue --> PreferenceService
  EmbeddingQueue --> RequirementService
  EmbeddingQueue --> EmbeddingService

  PollService --> PollUC
  MessageService --> PollUC
  NotificationService --> PollUC

  NotificationService --> NotificationUC

  SystemRequestService --> SystemRequestUC
  TripService --> SystemRequestUC
  MemberService --> SystemRequestUC
  HarnessService --> SystemRequestUC
  RunTokenService --> SystemRequestUC
  PlanService --> SystemRequestUC
  PlaceService --> SystemRequestUC
  OutlineService --> SystemRequestUC
  ChatService --> PlanUC

  FAQService --> AgentToolUC
  RunTokenService --> AgentToolUC
  PlanUC --> AgentToolUC
  PlanParameterService --> AgentToolUC
  PlaceService --> AgentToolUC
  TripService --> AgentToolUC
  MemberService --> AgentToolUC
  SystemRequestService --> AgentToolUC
  UserService --> AgentToolUC

  PlaceService --> PlaceUC
  RequirementService --> PlaceUC

  PlanService --> PlanUC
  PlanParameterService --> PlanUC
  TripService --> PlanUC
  MemberService --> PlanUC
  NotificationService --> PlanUC
  PlaceService --> PlanUC
  RequirementService --> PlanUC
  SystemRequestService --> PlanService
  RequirementService --> PlanService
  PlaceService --> PlanService
  TripService --> PlanService
  SolveQueue --> PlanService
  PlanService --> PlanCollector

  TripService --> TripRunUC
  PlanService --> TripRunUC
  MemberService --> TripRunUC
  AdjustmentService --> TripRunUC
  PlaceService --> TripRunUC
  UserService --> TripRunUC
  ChatService --> TripRunUC
  PlanParameterService --> TripRunUC

  TripService --> TripStarter

  RoadService --> PlanService
  RoadService --> PlaceService
  FareService --> PlanService
  RoadService --> AdjustmentService
  FareService --> AdjustmentService
  PlanService --> AdjustmentService
  FareService --> PlanUC
  AdjustmentService --> PlanUC

  OutlineService --> OutlineUC
  TripService --> OutlineUC
  MemberService --> OutlineUC
  OutlineService --> PlanUC

  WarningService --> TripRunUC

  TripService --> TripWatcher
  PlanService --> TripWatcher
  AdjustmentService --> TripWatcher
  WarningService --> TripWatcher
  MemberService --> TripWatcher
  PlaceService --> TripWatcher
  NotificationService --> TripWatcher
  ChatService --> TripWatcher
  TrafficSource --> WarningService
  WeatherSource --> WarningService

  OutlineUC --> AgentToolUC
  TripRunUC --> AgentToolUC
  PlanUC --> ReplanUC
  TripRunUC --> ReplanUC

  RoadService --> RoadJob
  RoadRouter --> RoadService

  ReferenceTripService --> CommunityUC
  PlaceService --> CommunityUC
  PlanService --> CommunityUC
  TripService --> CommunityUC

  UserService --> AdminUC
  PlaceService --> AdminUC
  ReferenceTripService --> AdminUC
  AuditService --> AdminUC

  LedgerService --> LedgerUC
  MemberService --> LedgerUC
  PlaceService --> LedgerUC
  NotificationService --> LedgerUC
```

`PlanService` and `PlanParameterService` read current-model stored vectors through the preference-score
repository; the former scores every member × candidate in one query, and the latter exposes readiness notes.
Neither request path calls the embedding or tag-interpreter adapters.

`HarnessService` is the reverse transport, not an HTTP client into the sandbox: `SystemRequestUC`
enqueues claims, `RequireServiceToken` admits only `POST /internal/harness/runs/claim`, and
`RequireRunToken` admits only that run's events/status routes. The Harness dials out; Gin never
dials in.

`TripWatcher` runs in every api replica and looks at the running chuyến đi. `WarningService` stores a cảnh báo hành trình under
the nhóm's lock and lends it to one replica to send, so the nhóm hears of a problem once. `TrafficSource` is TomTom, whose
answers are neither cached nor stored (its terms, 11.4); `WeatherSource` is Open-Meteo, cached for an hour. Only positions
and a time leave the app. Without them the trip goes on with the stored road times.

`RoadJob` is `cmd/roads`, run by hand through `tools/road-matrix.sh`. It is the only part that talks to Valhalla
(`RoadRouter`); `PlanService` and `AdjustmentService` read the stored road times (`docs/adr/0004`). The paths of
a phương án (`/plans/{plan_id}/paths`) are read by `PlanService` through `RoadService`; planning never loads them.

`FareService` reads the published prices from `plans.fares` in the config and the real ones members typed in
(`ride_prices`, without person or chuyến đi).
