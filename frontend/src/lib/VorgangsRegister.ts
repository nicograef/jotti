/**
 * Counts what a helper would lose in a forced reload, which waits while it is non-zero (docs/handbuch.md
 * §6.8). Register only via `useOffenerVorgang`: a leaked count blocks the reload.
 */
class VorgangsRegister {
  private offen = 0
  private interessenten = new Set<() => void>()

  // Pfeilfunktionen: `useSyncExternalStore` ruft sie ohne `this` und braucht stabile Referenzen.
  public anmelden = (): void => {
    this.offen += 1
    this.benachrichtigen()
  }

  public abmelden = (): void => {
    this.offen -= 1
    this.benachrichtigen()
  }

  public anzahlOffen = (): number => this.offen

  public abonnieren = (interessent: () => void): (() => void) => {
    this.interessenten.add(interessent)
    return () => {
      this.interessenten.delete(interessent)
    }
  }

  /** Nur für Tests. */
  public zuruecksetzen = (): void => {
    this.offen = 0
    this.benachrichtigen()
  }

  private benachrichtigen(): void {
    this.interessenten.forEach((interessent) => {
      interessent()
    })
  }
}

export const VorgangsRegisterSingleton = new VorgangsRegister()
