export type RequestStatus = 'failed' | 'cancelled' | 'completed' | 'processing';

export type AskUserValue = number | string | boolean | string[];

export type AskUserQuestion = {
  id: string;
  min?: number;
  max?: number;
  prompt: string;
  source?: string;
  required?: boolean;
  readOnly?: boolean;
  sourceLabel?: string;
  value?: null | AskUserValue;
  options?: { value: string; label: string }[];
  type:
    | 'vnd'
    | 'text'
    | 'date'
    | 'time'
    | 'place'
    | 'choice'
    | 'number'
    | 'integer'
    | 'confirm'
    | 'multi_choice';
};

export type PlanParameterValue = { value: unknown; source: string };

export type PlanParameterMessage = {
  text: string;
  quote?: string;
  placeId?: string;
  memberId?: string;
};

export type PlanParameterPlace = {
  name: string;
  source: string;
  placeId: string;
};

export type PlanParameters = {
  status: string;
  missingFields: string[];
  warnings: PlanParameterMessage[];
  unapplied: PlanParameterMessage[];
  conflicts: PlanParameterMessage[];
  requiredPlaces: PlanParameterPlace[];
  preferredPlaces: PlanParameterPlace[];
  fields: Record<string, PlanParameterValue>;
  conditions: {
    quote: string;
    label: string;
    source: string;
    memberId: string;
    memberName: string;
    effects: {
      kind: string;
      text: string;
      level: string;
      value?: number;
    }[];
  }[];
  members: {
    name: string;
    role: string;
    userId: string;
    source: string;
    declarationStatus: string;
    fields: Record<string, PlanParameterValue>;
    notes: { field: string; value: string; source: string }[];
  }[];
};

export type SystemToolCall = {
  status: string;
  result?: string;
  toolName: string;
  toolCallId: string;
  args: {
    kind?: string;
    reason?: string;
    questions?: AskUserQuestion[];
    warnings?: PlanParameterMessage[];
    unapplied?: PlanParameterMessage[];
    conflicts?: PlanParameterMessage[];
    places?: {
      name: string;
      source: string;
      placeId: string;
      required?: boolean;
      sourceLabel: string;
      preferred?: boolean;
    }[];
  };
};

export type SystemRequest = {
  id: string;
  body: string;
  answer?: string;
  createdAt: string;
  retryOfId?: string;
  status: RequestStatus;
  finishedAt?: null | string;
  toolCalls?: SystemToolCall[];
  result?: { error?: string; pendingQuestion?: string };
};

export type SystemRequestList = {
  page: number;
  pageSize: number;
  requests: SystemRequest[];
};

export type PlanItem = {
  day: number;
  seq: number;
  lat: number;
  lon: number;
  placeId: string;
  arriveAt: string;
  departAt: string;
  placeName: string;
  category?: string;
  /** The ticket for one person. */
  estCostVnd: number;
  feeUnknown?: boolean;
};

export type PlanDay = {
  day: number;
  /** Ids of the hotels the day starts from and ends at. */
  endBase?: string;
  items: PlanItem[];
  startBase?: string;
};

export type Plan = {
  id: string;
  title: string;
  tripId: string;
  endDate: string;
  days: PlanDay[];
  keptBy?: string;
  /** How many people the total is for. */
  people?: number;
  startDate: string;
  requestId?: string;
  keptByName?: string;
  /** For the whole nhóm: tickets, travel and lodging. */
  totalCostVnd: number;
  /** Mất hiệu lực: the nhóm lost a member who had declared after this was made. */
  invalidated?: boolean;
  keptAt?: null | string;
  /** Worked out for the nhóm as it is now; only the plan detail has these two. */
  costPerPersonVnd?: number;
  status: 'kept' | 'suggested';
  /** Places that stopped operating; only the plan detail lists them. */
  invalidPlaces?: { name: string; placeId: string }[];
  fits?: {
    met: number;
    total: number;
    userId: string;
    avatarUrl?: string;
    displayName: string;
  }[];
};

export type SuggestPlanInput = {
  days: number;
  avoid?: string[];
  budgetVnd: number;
  planCount?: number;
  startDate?: string;
  /** Place ids, on top of what the members declared. */
  mustVisit?: string[];
};

/** The first plan, and every plan found when several were asked for. */
export type SuggestedPlans = Plan & {
  plans?: Plan[];
  found?: number;
  requested?: number;
};

export type AssistantSuggestions = { plans: Plan[]; answer: string };

/** The phương án of one gợi ý of mine (UC-07-0001 10.2). */
export type SuggestionRun = {
  plans: Plan[];
  requestId: string;
  createdAt: string;
  /** Suggested again by the system for the whole nhóm, not asked by me. */
  forGroup?: boolean;
};

export type MapPlace = {
  id: string;
  lat: number;
  lon: number;
  name: string;
  /** The lodging every plan day starts from and returns to. */
  base?: boolean;
  category?: string;
  /** Tỉnh, thành phố the place is in. */
  province?: string;
  visitMinutes?: number;
  windows?: { openMinute: number; closeMinute: number }[];
};
