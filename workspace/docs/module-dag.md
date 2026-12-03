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
    RequireRunToken
  end

  AuthService --> Authenticate
  SessionService --> Authenticate
  UserService --> Authenticate
  MemberService --> RequireTripRole
  MemberService --> RequireMember
  RunTokenService --> RequireRunToken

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
