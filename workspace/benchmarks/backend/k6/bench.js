import http from 'k6/http';
import { check } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8088';
const TOKEN = __ENV.TOKEN || '';
const TRIP_ID = __ENV.TRIP_ID || '';
const SCENARIO = __ENV.SCENARIO || 'read';
const SUMMARY_OUT = __ENV.SUMMARY_OUT || '/tmp/k6-summary.json';

const summaryTrendStats = ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'];

export const options = SCENARIO === 'read'
  ? {
      vus: Number(__ENV.VUS || 5),
      duration: __ENV.DURATION || '30s',
      summaryTrendStats,
    }
  : {
      scenarios: {
        suggest: {
          executor: 'per-vu-iterations',
          vus: Number(__ENV.VUS || 2),
          iterations: Number(__ENV.ITERATIONS || 8),
          maxDuration: __ENV.MAX_DURATION || '180s',
        },
      },
      summaryTrendStats,
    };

export default function () {
  const headers = {
    Authorization: `Bearer ${TOKEN}`,
    'X-Bench-Scenario': SCENARIO,
  };

  if (SCENARIO === 'read') {
    const response = http.get(`${BASE_URL}/api/v1/trips/${TRIP_ID}`, {
      headers,
      tags: { endpoint: 'read_trip' },
    });
    check(response, { 'read status 200': (r) => r.status === 200 });
    return;
  }

  const payload = JSON.stringify({
    days: 2,
    plan_count: 1,
    budget_vnd: 2000000,
    start_date: '2026-12-20',
  });
  const response = http.post(`${BASE_URL}/api/v1/trips/${TRIP_ID}/plans/suggest`, payload, {
    headers: { ...headers, 'Content-Type': 'application/json' },
    tags: { endpoint: 'suggest' },
    timeout: '90s',
  });
  check(response, { 'suggest status 200': (r) => r.status === 200 });
}

export function handleSummary(data) {
  const compact = {
    scenario: SCENARIO,
    metrics: {
      http_req_duration: data.metrics.http_req_duration,
      http_reqs: data.metrics.http_reqs,
      http_req_failed: data.metrics.http_req_failed,
      iterations: data.metrics.iterations,
    },
  };
  return {
    [SUMMARY_OUT]: JSON.stringify(data, null, 2),
    stdout: JSON.stringify(compact),
  };
}
