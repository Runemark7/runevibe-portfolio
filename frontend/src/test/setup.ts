import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { Socket } from "node:net";
import { afterEach, expect, vi } from "vitest";

// fetch and XMLHttpRequest both end up here. Tests mock the API client instead.
const connect = vi.fn(() => {
  throw new Error("Network calls are blocked in tests. Mock the API client.");
});
Socket.prototype.connect = connect;

afterEach(() => {
  cleanup();
  // The app catches request errors, so throwing alone would not fail the test.
  const attempts = connect.mock.calls.length;
  connect.mockClear();
  expect(attempts, "network calls attempted by this test").toBe(0);
});

Object.defineProperty(window, "matchMedia", {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }),
});

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

window.ResizeObserver = ResizeObserverStub;
