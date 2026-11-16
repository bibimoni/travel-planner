import { TriangleAlertIcon } from 'lucide-react';

export default function ErrorsFormAlert({
  message,
}: {
  message: string | undefined;
}) {
  return (
    <span className='text-red-500 text-sm font-medium flex items-center gap-1'>
      <TriangleAlertIcon />
      {message || 'Unexpected Error!'}
    </span>
  );
}
