import { AppHeader } from '@/modules/layout/components/AppHeader';
import { RequireUser } from '@/modules/auth/components/RequireUser';
import { MapHeadStart } from '@/modules/layout/components/MapHeadStart';

/** Signed-in area: session check + header. Pages render inside <main>. */
export default function AppLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <MapHeadStart />
      <RequireUser>
        <div className='flex min-h-dvh flex-col bg-background'>
          <AppHeader />
          <main className='flex-1'>{children}</main>
        </div>
      </RequireUser>
    </>
  );
}
