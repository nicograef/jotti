// Whole-path allow-list: no dots, percent signs or backslashes, so neither a foreign host nor a traversal fits.
const APP_PFAD = /^\/(?:service|admin)\/(?:[\w-]+(?:\/[\w-]+)*\/?)?$/

/** The page to return to after a login, taken from `weiter`; null means the default page of the role. */
export function rueckwegNachLogin(suche: URLSearchParams): string | null {
  const weiter = suche.get('weiter')
  return weiter !== null && APP_PFAD.test(weiter) ? weiter : null
}
