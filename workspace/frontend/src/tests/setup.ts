import '@testing-library/jest-dom/vitest';

// Radix measures checkbox/radio internals; jsdom has no layout observer.
if (!globalThis.ResizeObserver) {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
}
