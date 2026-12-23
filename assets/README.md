# Marken-Assets

Dieses Verzeichnis hält die Master aller Marken-Assets. Davon abgeleitete Laufzeitkopien:

- `frontend/public/icons/`
- `website/public/icons/`
- `website/src/assets/jotti-symbol.png`
- `website/src/assets/jotti-symbol-klein.png`, 80 px hoch, für die Kopfzeile der Anleitung

Bei einer Änderung am Logo oder an den Icons werden zuerst die Master hier aktualisiert.
Danach werden die benötigten Größen in die Kopien übernommen.

| Datei                                   | Darstellung                                               | Einsatz                                                                                                                                                       |
| --------------------------------------- | --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `jotti-icon-dark-16.png`                | J-Symbol auf Slate-950, abgerundete Ecken                 | Favicon 16×16 im Dark Mode (`frontend/index.html`)                                                                                                            |
| `jotti-icon-dark-32.png`                | J-Symbol auf Slate-950, abgerundete Ecken                 | Favicon 32×32 im Dark Mode (`frontend/index.html`, `website/src/layouts/Landing.astro`)                                                                       |
| `jotti-icon-dark-64.png`                | J-Symbol auf Slate-950, abgerundete Ecken                 | Master ohne Laufzeitkopie                                                                                                                                     |
| `jotti-icon-light-16.png`               | J-Symbol auf Slate-50, abgerundete Ecken                  | Favicon 16×16 im Light Mode, PWA-Manifest                                                                                                                     |
| `jotti-icon-light-32.png`               | J-Symbol auf Slate-50, abgerundete Ecken                  | Favicon 32×32 im Light Mode und Fallback-Favicon in App und Website, PWA-Manifest                                                                             |
| `jotti-icon-light-64.png`               | J-Symbol auf Slate-50, abgerundete Ecken                  | PWA-Manifest (64×64)                                                                                                                                          |
| `jotti-logo-full-dark.png`              | J und Wortmarke auf Slate-950 (`#020617`)                 | Marketing und Druck; von keinem Build eingebunden                                                                                                             |
| `jotti-logo-full-light-transparent.png` | J und Wortmarke, transparenter Hintergrund                | Marketing und Druck; von keinem Build eingebunden                                                                                                             |
| `jotti-logo-full-light.png`             | J und Wortmarke auf Slate-50 (`#f8fafc`)                  | Marketing und Druck; von keinem Build eingebunden                                                                                                             |
| `jotti-logo-icon-dark.png`              | Quadratisches App-Icon, abgerundet, Hintergrund Slate-950 | PWA-Startbildschirm-Icon (Dark) im Manifest                                                                                                                   |
| `jotti-logo-icon-light.png`             | Quadratisches App-Icon, abgerundet, Hintergrund Slate-50  | PWA-Startbildschirm-Icon (Light) im Manifest, Apple Touch Icon der App; auf 180 px verkleinert auch der Website (`website/public/icons/apple-touch-icon.png`) |
| `jotti-symbol.png`                      | Freigestelltes J, transparenter Hintergrund               | Website (`website/src/assets/`, importiert von `Landing.astro`)                                                                                               |

Die Master hier und die Kopien unter `website/` tragen den Spektral-Verlauf, `frontend/public/icons/`
das grüne `J`. Die Vier-Stellen-Regel für Spektral im App-Frontend (`frontend/src/index.css`) deckt die Icon-Assets nicht ab.
Wer die Master ungeprüft in alle Kopien schiebt, tauscht das App-Favicon aus.
