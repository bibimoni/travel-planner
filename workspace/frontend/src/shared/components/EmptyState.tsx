import { cn } from '@/shared/lib/utils';

type EmptyStateProps = {
  title: string;
  className?: string;
  description?: string;
  icon?: React.ReactNode;
  action?: React.ReactNode;
};

export function EmptyState({
  icon,
  title,
  action,
  className,
  description,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        'flex flex-col items-center gap-3 rounded-lg border border-dashed bg-card px-6 py-10 text-center',
        className
      )}
    >
      {icon && (
        <div className='text-subtle-foreground [&_svg]:size-8'>{icon}</div>
      )}
      <p className='font-semibold'>{title}</p>
      {description && (
        <p className='max-w-sm text-sm text-muted-foreground'>{description}</p>
      )}
      {action}
    </div>
  );
}
