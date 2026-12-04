export type RequestStatus = 'failed' | 'cancelled' | 'completed' | 'processing';

export type SystemRequest = {
  id: string;
  body: string;
  answer?: string;
  createdAt: string;
  retryOfId?: string;
  status: RequestStatus;
  finishedAt?: null | string;
  result?: { error?: string };
};

export type SystemRequestList = {
  page: number;
  pageSize: number;
  requests: SystemRequest[];
};

export type PlanItem = {
  day: number;
  seq: number;
  placeId: string;
  arriveAt: string;
  departAt: string;
  placeName: string;
  category?: string;
  estCostVnd: number;
};

export type PlanDay = {
  day: number;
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
  startDate: string;
  requestId?: string;
  keptByName?: string;
  totalCostVnd: number;
  keptAt?: null | string;
  status: 'kept' | 'suggested';
};

export type SuggestPlanInput = {
  days: number;
  budgetVnd: number;
  startDate?: string;
};
