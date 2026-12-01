import { ProfileShell } from '@/modules/profile/components/ProfileShell';

export default function ProfileLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <ProfileShell>{children}</ProfileShell>;
}
