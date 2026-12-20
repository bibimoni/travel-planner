import http from 'k6/http';
import { check } from 'k6';
import { Counter, Trend } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8088';
const TOKEN = __ENV.TOKEN || '';
const TRIP_ID = __ENV.TRIP_ID || '';
const SCENARIO = __ENV.SCENARIO || 'read-rate';
const SUMMARY_OUT = __ENV.SUMMARY_OUT || '/tmp/k6-user-load-summary.json';
const REQUEST_TIMEOUT = __ENV.REQUEST_TIMEOUT || '60s';

const successRequests = new Counter('success_requests');
const failedRequests = new Counter('failed_requests');
const successDuration = new Trend('success_duration', true);
const status200 = new Counter('status_200');
const status4xx = new Counter('status_4xx');
const status5xx = new Counter('status_5xx');
const transportErrors = new Counter('transport_errors');

const summaryTrendStats = ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'];

const optionsByScenario = {
  'read-rate': {
    scenarios: {
      read: {
        executor: 'constant-arrival-rate',
        rate: Number(__ENV.RATE || 100),
        timeUnit: '1s',
        duration: __ENV.DURATION || '60s',
        preAllocatedVUs: Number(__ENV.PRE_VUS || 30),
        maxVUs: Number(__ENV.MAX_VUS || 300),
        gracefulStop: __ENV.GRACEFUL_STOP || '15s',
      },
    },
    summaryTrendStats,
  },
  suggest: {
    scenarios: {
      suggest: {
        executor: 'per-vu-iterations',
        vus: Number(__ENV.VUS || 8),
        iterations: Number(__ENV.ITERATIONS || 1),
        maxDuration: __ENV.MAX_DURATION || '90s',
        gracefulStop: __ENV.GRACEFUL_STOP || '15s',
      },
    },
    summaryTrendStats,
  },
};

if (!optionsByScenario[SCENARIO]) throw new Error(`unknown SCENARIO: ${SCENARIO}`);
export const options = optionsByScenario[SCENARIO];

export default function () {
  const headers = {
    Authorization: `Bearer ${TOKEN}`,
    'X-Bench-Scenario': SCENARIO,
  };

  const isRead = SCENARIO === 'read-rate';
  let response;
  if (isRead) {
    response = http.get(`${BASE_URL}/api/v1/trips/${TRIP_ID}`, {
      headers,
      tags: { endpoint: 'read_trip' },
      timeout: REQUEST_TIMEOUT,
    });
  } else {
    const payload = JSON.stringify({
      days: 2,
      plan_count: 1,
      budget_vnd: 2000000,
      start_date: '2026-12-20',
    });
    response = http.post(`${BASE_URL}/api/v1/trips/${TRIP_ID}/plans/suggest`, payload, {
      headers: { ...headers, 'Content-Type': 'application/json' },
      tags: { endpoint: 'suggest' },
      timeout: REQUEST_TIMEOUT,
    });
  }

  const ok = check(response, {
    'status 200': (r) => r.status === 200,
  });
  if (ok) {
    successRequests.add(1);
    successDuration.add(response.timings.duration);
  } else {
    failedRequests.add(1);
  }
  if (response.status === 200) status200.add(1);
  else if (response.status >= 400 && response.status < 500) status4xx.add(1);
  else if (response.status >= 500) status5xx.add(1);
  else transportErrors.add(1);
}

export function handleSummary(data) {
  const compact = {
    scenario: SCENARIO,
    metrics: {
      http_req_duration: data.metrics.http_req_duration,
      success_duration: data.metrics.success_duration,
      http_reqs: data.metrics.http_reqs,
      http_req_failed: data.metrics.http_req_failed,
      iterations: data.metrics.iterations,
      success_requests: data.metrics.success_requests,
      failed_requests: data.metrics.failed_requests,
      status_200: data.metrics.status_200,
      status_4xx: data.metrics.status_4xx,
      status_5xx: data.metrics.status_5xx,
      transport_errors: data.metrics.transport_errors,
    },
  };
  return {
    [SUMMARY_OUT]: JSON.stringify(data, null, 2),
    stdout: JSON.stringify(compact),
  };
}
