// The production CSP blocks inline scripts, and a module script would run after first paint and
// flash the wrong theme. Shares Starlight's store (`starlight-theme`; empty = follow system).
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
