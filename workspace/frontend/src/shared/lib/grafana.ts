import { GRAFANA_CONFIG } from '@/shared/config/grafana';

type GrafanaDashboardOptions = {
  to?: string;
  from?: string;
  kiosk?: boolean;
  theme?: 'dark' | 'light';
};

export const getGrafanaDashboardUrl = (
  uid: string,
  { to, from, kiosk, theme }: GrafanaDashboardOptions = {}
) => {
  const params = new URLSearchParams({ orgId: String(GRAFANA_CONFIG.orgId) });

  if (from) params.set('from', from);
  if (to) params.set('to', to);
  if (theme) params.set('theme', theme);
  if (kiosk) params.set('kiosk', '');

  return `${GRAFANA_CONFIG.baseUrl}/d/${uid}?${params.toString()}`;
};
