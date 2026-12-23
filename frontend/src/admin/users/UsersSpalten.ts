// Header (Users.tsx) und Zeilen (UserRow.tsx) müssen dieselbe Konstante
// verwenden: es sind unabhängige Grid-Container, `fr`/`auto` lösen sonst pro
// Container auf und die Spaltenbreiten driften auseinander.
// Am Handy stehen die Werte einer Zeile untereinander, im Ausdruck nie.
export const BENUTZER_SPALTEN =
  'grid grid-cols-[1.4fr_1fr_0.8fr_96px] items-center gap-x-3 max-sm:not-print:grid-cols-[1fr_auto]'
