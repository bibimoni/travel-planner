import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';

const DOCS = {
  terms: { href: ROUTES.LEGAL.TERMS, label: 'Điều khoản sử dụng' },
  privacy: { href: ROUTES.LEGAL.PRIVACY, label: 'Chính sách quyền riêng tư' },
};

type LegalLinkProps = {
  /** Heading id in the document, e.g. "ai-thay-gi". */
  section?: string;
  className?: string;
  doc: keyof typeof DOCS;
};

/** Link to a static legal page; a new tab keeps what the person was filling in. */
export function LegalLink({ doc, section, className }: LegalLinkProps) {
  return (
    <a
      rel='noopener'
      target='_blank'
      href={DOCS[doc].href + (section ? `#${section}` : '')}
      className={cn(
        'font-medium text-primary underline-offset-2 hover:underline',
        className
      )}
    >
      {DOCS[doc].label}
    </a>
  );
}
