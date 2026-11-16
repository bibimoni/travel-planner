export const GRAFANA_CONFIG = {
  orgId: 1,
  // Nginx serves Grafana under /grafana behind auth_request (Gin API role check).
  baseUrl: process.env.NEXT_PUBLIC_GRAFANA_URL ?? '/grafana',
  dashboards: {
    // Fill in with Grafana dashboard UIDs once they are provisioned.
  } satisfies Record<string, string>,
} as const;
