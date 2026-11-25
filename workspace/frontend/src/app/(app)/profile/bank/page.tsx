import type { Metadata } from 'next';

import { BankAccountForm } from '@/modules/profile/components/BankAccountForm';

export const metadata: Metadata = { title: 'Tài khoản nhận tiền' };

export default function Page() {
  return <BankAccountForm />;
}
