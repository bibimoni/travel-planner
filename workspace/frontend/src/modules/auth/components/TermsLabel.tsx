import { ROUTES } from '@/shared/constants/routes';

const linkClass = 'font-medium text-primary underline-offset-2 hover:underline';

/** "Tôi đồng ý với Điều khoản… và Chính sách…" (opens in a new tab). */
export function TermsLabel() {
  return (
    <span>
      Tôi đồng ý với{' '}
      <a
        rel='noopener'
        target='_blank'
        className={linkClass}
        href={ROUTES.LEGAL.TERMS}
      >
        Điều khoản sử dụng
      </a>{' '}
      và{' '}
      <a
        rel='noopener'
        target='_blank'
        className={linkClass}
        href={ROUTES.LEGAL.PRIVACY}
      >
        Chính sách quyền riêng tư
      </a>{' '}
      của HarmoTrek
    </span>
  );
}
