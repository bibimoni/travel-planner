import { redirect } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';

export default function OnboardingIndex() {
  redirect(ROUTES.ONBOARDING.STEP(1));
}
