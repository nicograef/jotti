import { BackendError, VerbindungsFehler } from './Backend'

// Die Korrelations-ID der Backend-Antwort macht einen gemeldeten Fehler im
// Server-Log auffindbar; ohne Referenz bleibt die Meldung unverändert.
export function appendReferenz(message: string, referenz?: string): string {
  return referenz ? `${message} Referenz: ${referenz}` : message
}

// Zentrale Meldung je Backend-Fehlercode.
const commonErrorMessages: Record<string, string> = {
  onetime_password_locked:
    'Das Einmalpasswort wurde nach zu vielen Fehlversuchen gesperrt. Bitte einen Admin um ein neues Einmalpasswort.',
  already_has_password:
    'Für diesen Benutzer wurde bereits ein Passwort gesetzt.',
  betreiber_nicht_konfiguriert:
    'Die Betreiberdaten sind unvollständig. Bitte im Bereich Finanzamt vervollständigen und erneut versuchen.',
  buchungen_nach_kassensturz:
    'Seit der Zählung wurde noch gebucht. Zähl das Bargeld neu und trag den Betrag ein.',
  cannot_deactivate_self:
    'Der aktuell angemeldete Benutzer kann nicht deaktiviert werden. Bitte einen anderen Benutzer wählen.',
  cannot_delete_self:
    'Der aktuell angemeldete Benutzer kann nicht gelöscht werden. Bitte einen anderen Benutzer wählen.',
  cannot_demote_self:
    'Die eigene Rolle kann nicht geändert werden. Bitte einen anderen Administrator darum bitten.',
  druckstation_nicht_konfiguriert:
    'Für diese Station ist kein Drucker konfiguriert. Bitte zuerst eine Drucker-IP eintragen, dann den Testbon senden.',
  conflict:
    'Die Daten wurden gerade von jemand anderem geändert. Bitte die Ansicht neu öffnen.',
  invalid_json:
    'Die Anfrage konnte nicht verarbeitet werden. Bitte Eingaben prüfen und erneut versuchen.',
  invalid_produkt_data:
    'Die Produktdaten sind ungültig. Bitte alle Felder prüfen.',
  invalid_tisch_data: 'Die Tischdaten sind ungültig. Bitte Eingaben prüfen.',
  invalid_variante_data:
    'Die Variantendaten sind ungültig. Bitte Eingaben prüfen.',
  insufficient_permissions:
    'Dafür fehlen die nötigen Berechtigungen. Bitte einen Administrator kontaktieren.',
  tisch_not_found:
    'Der Tisch wurde nicht gefunden. Bitte zur Tischübersicht zurückkehren und neu öffnen.',
  tisch_not_active: 'Dieser Tisch ist aktuell nicht aktiv.',
  tisch_already_exists:
    'Ein Tisch mit diesem Namen existiert bereits. Bitte einen anderen Namen verwenden.',
  kasse_nicht_geoeffnet:
    'Die Kasse ist noch nicht geöffnet. Bitte zuerst eine Kassensitzung eröffnen.',
  kasse_wird_abgeschlossen:
    'Die Kasse wird gerade abgeschlossen. Bitte warten, bis der Abschluss fertig ist, und dann erneut versuchen.',
  kasse_bereits_geoeffnet:
    'Es gibt bereits eine offene Kassensitzung. Bitte zuerst die aktuelle Kassensitzung abschließen.',
  kassenbeleg_drucker_nicht_konfiguriert:
    'Für Kassenbelege ist kein Drucker konfiguriert. Bitte die Druckstation-Einstellungen prüfen.',
  kein_pfand_produkt:
    'Dieses Produkt ist kein Pfand-Produkt mehr. Bitte die Ansicht neu öffnen.',
  login_throttled:
    'Zu viele Fehlversuche. Bitte kurz warten und dann erneut anmelden.',
  password_too_weak:
    'Das Passwort ist zu schwach. Bitte ein stärkeres Passwort verwenden.',
  pfand_noch_verknuepft:
    'Varianten verknüpfen dieses Produkt als Pfand. Bitte zuerst ihre Pfand-Verknüpfung entfernen.',
  pfand_steuersatz_abweichend:
    'Pfand und Variante brauchen denselben Steuersatz.',
  pfand_verkettet:
    'Ein Pfand-Produkt bringt selbst kein Pfand mit. Bitte zuerst die Pfand-Verknüpfungen seiner Varianten entfernen.',
  pfand_ziel_ungueltig:
    'Das gewählte Pfand ist keine Pfand-Variante mehr. Bitte die Ansicht neu öffnen.',
  pfandrueckgabe_abweichend:
    'Diese Pfandrückgabe wurde mit anderer Auswahl schon gebucht. Bitte Historie prüfen und neu erfassen.',
  position_nicht_bezahlbar:
    'Mindestens eine Position ist nicht mehr bezahlbar. Bitte die Ansicht neu öffnen.',
  // Kontextneutral: Den Code liefert auch der Direktverkauf, der keinen Tisch hat.
  position_nicht_stornierbar:
    'Mindestens eine Position kann nicht storniert werden. Bitte die Ansicht neu öffnen.',
  position_nicht_umbuchbar:
    'Mindestens eine Position kann nicht umgebucht werden. Bitte die Ansicht neu öffnen.',
  produkt_already_exists:
    'Ein Produkt mit diesem Namen existiert bereits. Bitte einen anderen Namen verwenden.',
  produkt_not_found:
    'Das Produkt wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  rate_limited:
    'Zu viele Anfragen in kurzer Zeit. Bitte einen Moment warten und erneut versuchen.',
  request_too_large:
    'Die Anfrage ist zu groß. Bitte weniger Daten auf einmal senden und erneut versuchen.',
  stornierung_not_found: 'Die Stornierung wurde nicht gefunden.',
  rueckgabe_not_found:
    'Die Pfandrückgabe wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  tisch_saldo_offen:
    'Dieser Tisch hat noch einen offenen Saldo. Bitte zuerst abrechnen, dann lässt er sich deaktivieren oder löschen.',
  tische_saldo_offen:
    'Es gibt noch offene Tische mit ausstehenden Beträgen. Bitte alle Tische abrechnen.',
  tse_nicht_konfiguriert:
    'Die TSE ist nicht konfiguriert. Bitte sie im Bereich Finanzamt einrichten.',
  tse_setup_laeuft_bereits:
    'An der TSE-Konfiguration wird gerade geschrieben. Bitte warten, bis der laufende Vorgang abgeschlossen ist, und dann erneut versuchen.',
  tse_verbindung_fehlgeschlagen:
    'Die Verbindung zur TSE ist fehlgeschlagen. Bitte Verbindung und TSE-Konfiguration prüfen.',
  umbuchung_gleicher_tisch:
    'Umbuchung auf denselben Tisch ist nicht möglich. Bitte einen anderen Ziel-Tisch wählen.',
  user_inactive:
    'Dieser Benutzer ist inaktiv. Bitte einen Administrator kontaktieren.',
  user_not_found:
    'Der Benutzer wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  username_already_exists:
    'Dieser Benutzername ist bereits vergeben. Bitte einen anderen Benutzernamen wählen.',
  validation_error: 'Bitte die Eingaben prüfen und erneut versuchen.',
  variante_nicht_aktiv:
    'Ein Artikel ist nicht mehr verfügbar. Bitte die Ansicht neu öffnen.',
  variante_not_found:
    'Die Variante wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  verkauf_not_found:
    'Der Verkauf wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  // Derselbe Schlüssel mit anderem Inhalt: gebucht ist eine andere Fassung.
  vorgang_abweichend:
    'Dieser Vorgang wurde mit anderer Auswahl schon gebucht. Bitte Historie prüfen und neu erfassen.',
  zahlung_not_found:
    'Die Zahlung wurde nicht gefunden. Bitte die Ansicht neu öffnen.',
  zuordnung_nicht_moeglich:
    'Produkt oder Drucker gibt es nicht mehr. Bitte die Ansicht neu öffnen.',
  zusatzdrucker_nicht_konfiguriert:
    'Für diesen Drucker ist keine Drucker-IP eingetragen. Bitte zuerst eine Drucker-IP eintragen, dann den Testbon senden.',
  zusatzdrucker_not_found:
    'Diesen Drucker gibt es nicht mehr. Bitte die Ansicht neu öffnen.',
}

interface ErrorMessageOptions {
  actionLabel: string
  error: unknown
  byCode?: Record<string, string> | undefined
  // Only for Service bookings: they carry an idempotency key, so a retry is safe.
  doppeltGesichert?: boolean
}

export function getActionErrorMessage({
  actionLabel,
  error,
  byCode = {},
  doppeltGesichert = false,
}: ErrorMessageOptions): string {
  const nochmal = doppeltGesichert
    ? 'Tippe nochmal – es wird nicht doppelt gebucht.'
    : 'Tippe nochmal.'

  if (error instanceof VerbindungsFehler) {
    return error.art === 'keine-antwort'
      ? `Keine Antwort von der Kasse. ${nochmal}`
      : 'Keine Verbindung zur Kasse. Prüfe das WLAN und tippe nochmal.'
  }

  const fallback = `${actionLabel} fehlgeschlagen. Bitte erneut versuchen.`

  if (error instanceof BackendError) {
    const eigene = Object.hasOwn(byCode, error.code)
      ? byCode[error.code]
      : undefined
    if (eigene !== undefined) {
      return eigene
    }

    if (
      error.status >= 500 ||
      error.code === 'internal_server_error' ||
      error.code === 'unknown'
    ) {
      return appendReferenz(
        `Die Kasse meldet einen Fehler. ${nochmal}`,
        error.referenz,
      )
    }

    const gemeinsame = Object.hasOwn(commonErrorMessages, error.code)
      ? commonErrorMessages[error.code]
      : undefined
    if (gemeinsame !== undefined) {
      return gemeinsame
    }

    return fallback
  }

  return fallback
}
