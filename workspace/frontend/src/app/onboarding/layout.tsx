import type { Metadata } from 'next';

import { RequireUser } from '@/modules/auth/components/RequireUser';
import { OnboardingProvider } from '@/modules/preferences/components/OnboardingProvider';

export const metadata: Metadata = { title: 'Sở thích du lịch' };

export default function OnboardingLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <RequireUser>
      <OnboardingProvider>{children}</OnboardingProvider>
    </RequireUser>
  );
}
