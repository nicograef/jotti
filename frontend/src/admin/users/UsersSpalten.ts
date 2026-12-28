// Kopf und Zeilen sind getrennte Grid-Container und müssen dieselben Spalten tragen, sonst
// driften `fr` und `auto`. Am Handy stehen die Werte untereinander, im Ausdruck nie.
export const BENUTZER_SPALTEN =
  'grid grid-cols-[1.4fr_1fr_0.8fr_96px] items-center gap-x-3 max-sm:not-print:grid-cols-[1fr_auto]'
