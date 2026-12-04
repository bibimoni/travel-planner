# Module DAG

```mermaid
graph LR
  subgraph service
    UserService
    AuthService
    SessionService
    PreferenceService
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
    AdjustmentService
    ReferenceTripService
    LedgerService
    AuditService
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

  FriendService --> FriendUC
  UserService --> FriendUC
  NotificationService --> FriendUC

  TripService --> GroupUC
  MemberService --> GroupUC
  ChatService --> GroupUC
  NotificationService --> GroupUC

  InviteService --> InviteUC
  MemberService --> InviteUC
  FriendService --> InviteUC
  UserService --> InviteUC
  NotificationService --> InviteUC

  TripService --> TripUC
  MemberService --> TripUC
  ChatService --> TripUC
  UserService --> TripUC

  MessageService --> MessageUC
  ChatService --> MessageUC

  RequirementService --> RequirementUC
  PlaceService --> RequirementUC
  MessageService --> RequirementUC

  PollService --> PollUC
  MessageService --> PollUC
  NotificationService --> PollUC

  NotificationService --> NotificationUC

  SystemRequestService --> SystemRequestUC
  TripService --> SystemRequestUC
  MemberService --> SystemRequestUC
  HarnessService --> SystemRequestUC
  RunTokenService --> SystemRequestUC

  FAQService --> AgentToolUC
  RunTokenService --> AgentToolUC

  PlaceService --> PlaceUC
  RequirementService --> PlaceUC

  PlanService --> PlanUC
  RequirementService --> PlanUC
  PlaceService --> PlanUC
  TripService --> PlanUC
  MessageService --> PlanUC

  TripService --> TripRunUC
  PlanService --> TripRunUC
  AdjustmentService --> TripRunUC
  MessageService --> TripRunUC
  NotificationService --> TripRunUC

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

`HarnessService` is the reverse transport, not an HTTP client into the sandbox: `SystemRequestUC`
enqueues claims, `RequireServiceToken` admits only `POST /internal/harness/runs/claim`, and
`RequireRunToken` admits only that run's events/status routes. The Harness dials out; Gin never
dials in.
