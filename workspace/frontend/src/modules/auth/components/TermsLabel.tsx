import { LegalLink } from '@/shared/components/LegalLink';

/** "Tôi đồng ý với Điều khoản… và Chính sách…" (opens in a new tab). */
export function TermsLabel() {
  return (
    <span>
      Tôi đồng ý với <LegalLink doc='terms' /> và <LegalLink doc='privacy' />{' '}
      của HarmoTrek
    </span>
  );
}
