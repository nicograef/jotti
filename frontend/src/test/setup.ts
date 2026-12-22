import '@testing-library/jest-dom/vitest'

// Replaces jsdom's window.matchMedia: reduced motion reports as active, so useCountUp
// returns its end value at once. useIsMobile only subscribes; set its width with setViewportWidth.
class FakeMediaQueryList extends EventTarget implements MediaQueryList {
  readonly matches: boolean
  readonly media: string
  onchange: MediaQueryList['onchange'] = null

  constructor(query: string) {
    super()
    this.media = query
    this.matches = query.includes('prefers-reduced-motion')
  }

  // The fake never changes, so a legacy listener is never called.
  addListener(): void {
    return undefined
  }

  removeListener(): void {
    return undefined
  }
}

if (typeof window !== 'undefined') {
  window.matchMedia = (query: string): MediaQueryList =>
    new FakeMediaQueryList(query)
}

// jsdom lacks ResizeObserver, which Radix poppers, input-otp and the tab list
// subscribe to; without a layout engine there is nothing to observe.
class NoopResizeObserver implements ResizeObserver {
  observe(): void {
    return undefined
  }

  unobserve(): void {
    return undefined
  }

  disconnect(): void {
    return undefined
  }
}

if (typeof globalThis.ResizeObserver !== 'function') {
  globalThis.ResizeObserver = NoopResizeObserver
}

// jsdom lacks scrollIntoView, which Radix Select calls when it focuses an option;
// without a layout engine it has no effect.
if (typeof Element !== 'undefined') {
  const proto: { scrollIntoView?: () => void } = Element.prototype
  proto.scrollIntoView ??= () => undefined
}
