// useIsMobile mounts each Abschluss in drawer or column, never both, so its state and
// idempotency key exist once.
export function ServiceSplitLayout({
  auswahl,
  abschluss,
}: {
  auswahl: React.ReactNode
  // Ein <aside> mit variant="spalte".
  abschluss: React.ReactNode
}) {
  return (
    <div className="grid h-full grid-cols-[minmax(0,1fr)_22rem] gap-6 xl:grid-cols-[minmax(0,1fr)_26rem]">
      <div className="min-h-0 overflow-y-auto">{auswahl}</div>
      {abschluss}
    </div>
  )
}
