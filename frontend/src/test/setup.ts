import '@testing-library/jest-dom/vitest'

// Reduced motion reports as active, so useCountUp returns its end value at once. useIsMobile only
// subscribes; set its width with setViewportWidth.
class FakeMediaQueryList extends EventTarget implements MediaQueryList {
  readonly matches: boolean
  readonly media: string
  onchange: MediaQueryList['onchange'] = null

  constructor(query: string) {
    super()
    this.media = query
    this.matches = query.includes('prefers-reduced-motion')
  }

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

// jsdom lacks it; Radix poppers, input-otp and the tab list subscribe to it.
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

// jsdom lacks it; Radix Select calls it when it focuses an option.
if (typeof Element !== 'undefined') {
  const proto: { scrollIntoView?: () => void } = Element.prototype
  proto.scrollIntoView ??= () => undefined
}
