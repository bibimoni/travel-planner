import { redirect } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';

export default function ProfileIndex() {
  redirect(ROUTES.PROFILE.PREFERENCES);
}
