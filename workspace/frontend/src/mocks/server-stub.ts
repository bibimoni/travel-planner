/**
 * MSW's browser entry has no Node build. next.config.ts aliases
 * `msw/browser` to this file outside the browser so the SSR pass of
 * src/app/mock-provider.tsx still compiles; it is never called there.
 */
export const setupWorker = () => {
  throw new Error('msw/browser is only available in the browser');
};
