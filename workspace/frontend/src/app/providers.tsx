'use client';

import { useState } from 'react';

import { QueryClientProvider } from '@tanstack/react-query';

import { Toaster } from '@/shared/components/ui/sonner';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { TooltipProvider } from '@/shared/components/ui/tooltip';

import { MockProvider } from './mock-provider';

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(makeQueryClient);

  return (
    <MockProvider>
      <QueryClientProvider client={queryClient}>
        <TooltipProvider delayDuration={200}>
          {children}
          <Toaster position='top-center' />
        </TooltipProvider>
      </QueryClientProvider>
    </MockProvider>
  );
}
