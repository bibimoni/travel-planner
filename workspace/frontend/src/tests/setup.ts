import '@testing-library/jest-dom/vitest';

// Radix measures checkbox/radio internals; jsdom has no layout observer.
if (!globalThis.ResizeObserver) {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
}

// jsdom has no layout, so scrolling an element into view is missing too.
if (!Element.prototype.scrollIntoView)
  Element.prototype.scrollIntoView = () => {};
