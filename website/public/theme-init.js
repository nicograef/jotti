// Pre-paint theme init, loaded from public/ via a classic synchronous
// `<script is:inline src>` (no type=module/defer/async): the production CSP
// (`script-src 'self'`) blocks inline scripts, and a module script would run
// only after first paint and flash the wrong theme. Reads Starlight's own store
// (localStorage `starlight-theme`: light/dark, empty = follow system).
;(() => {
  const storedTheme =
    typeof localStorage === 'undefined'
      ? ''
      : (localStorage.getItem('starlight-theme') ?? '')
  const theme =
    storedTheme ||
    (window.matchMedia('(prefers-color-scheme: light)').matches
      ? 'light'
      : 'dark')
  document.documentElement.dataset.theme = theme === 'light' ? 'light' : 'dark'
})()
