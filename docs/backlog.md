# Backlog

Offene Produktentscheidungen und Folgekandidaten.

## Produktentscheidungen

- [ ] Rabatt und Gutschrift: Ein Verein fragt danach. Eine Gutschrift für ein reklamiertes Getränk deckt
      die Stornierung ab. Ein Rabatt bräuchte eine negative Positionszeile vom Typ „Rabatt" je Steuersatz
      (DSFinV-K Tz. 4.2.4) und Folgeversionen der Zahlungs-Events. Offen: nur bei weiterer Nachfrage.

## Folgekandidaten

- [ ] Status-Seite: Eine alte `install.json` mit einer Subdomain, die den Subdomain-Regex verletzt,
      lässt den Proxy nur mit der internen CA weiterlaufen. Die Status-Seite rät dann zu einem
      Neustart, der nichts ändert. Der Fall ist theoretisch, weil acme-dns Kleinbuchstaben-UUIDs
      vergibt.
- [ ] Bondrucker ohne Statusantwort: Manche Drucker antworten nie auf `DLE EOT`. Dann erkennt das Relay
      weder leeres Papier noch einen Hänger und meldet jeden Bon als gedruckt. Kein Verein hat so ein
      Modell gemeldet. Trifft es einen: Modell im Leitfaden ausschließen.
- [ ] Umlaute auf Epson-Bondruckern (#144): jotti druckt in PC437 (`ESC t 0`), der Testbon zeigt
      eine Umlautzeile. Offen: Druckprobe auf Epson TM-T20IV und Sam4s Hcube.
- [ ] Migration vorab gegen eine Kopie prüfen: `make prod-update` sichert vor der Migration und nennt
      bei einem Fehlschlag den Restore-Weg. Eine Migration, die an Bestandsdaten scheitert, fällt aber
      erst im Live-Stack auf, der dann nicht mehr hochfährt ([Regel 3](../database/migrations/README.md)).
      `scripts/prod-backup-verify.sh` spielt den Dump schon in ein Wegwerf-Postgres. Vor `up -d` dort das
      `jotti-migrate`-Image der Zielversion laufen lassen. Dessen `CMD` erwartet den Host `postgres`.
- [ ] IPv6 im Public-Stack: `app-network` hat kein IPv6. Alle Handys mit IPv6 erscheinen deshalb unter einer
      Adresse und teilen sich das Limit von 30 Anfragen pro Sekunde. Kein Verein hat das gemeldet.
      `enable_ipv6` braucht Docker 27 auf den Servern. Angehen, sobald ein Verein Fehler 429 meldet.
- [ ] Zweite Meinung zum DSFinV-K-Export: Einen Export aus fiskaly TEST einmal im Browser prüfen lassen, nie
      echte Vereinsdaten. Caseware nennt kostenlos die Zahl kritischer Fehler, Fiskal-Check zusätzlich
      Details für 50 € netto. Die API von AmadeusVerify scheidet aus: 150 € netto im Monat, nicht für Tests gedacht.
- [ ] Lasttest: Die FAQ legt jotti auf Teams bis 30 Helfer aus, der Self-Hosting-Leitfaden
      nennt einen kleinen VPS. Keine Messung stützt beides, das Repo hat keinen Lasttest. Ein Verein
      fragt nach der Grenze unter hoher Last. Einmal messen: 30 Servicekräfte buchen und kassieren
      parallel gegen den Prod-Stack mit fiskaly-Testumgebung. Das Ergebnis als Grenze in FAQ und
      Leitfaden eintragen.
- [ ] WLAN mit mehreren Access Points: Ein Verein hatte drei Router unter derselben SSID. Jedes Handy
      musste nach einem Wechsel die Adresse neu eingeben; mit einem Router lief es. Das WLAN hatte kein Internet,
      mobile Daten waren aus. Ursache klären und in die Fehlersuche des Leitfadens aufnehmen.
- [ ] Visual-C++-Laufzeit ohne Internet: `jotti.exe` lädt sie beim ersten Start von Microsoft. Zwei Wege machen
      das überflüssig. Erstens Postgres selbst mit MinGW-w64 bauen: Das braucht weder die Dateien noch
      eine Lizenz von Microsoft (ungeprüft). Zweitens die drei DLLs mitliefern: Das verlangt eine
      Visual-Studio-Lizenz und einen Zusatz in den Nutzungsbedingungen.
- [ ] Code-Signatur für `jotti.exe`: Ohne sie zeigt Windows „Unbekannter Herausgeber". Smart App Control
      sperrt die Datei auf manchen Windows-11-Rechnern ganz. Der Leitfaden erklärt beides. Ein Zertifikat
      oder der Microsoft Store löst es. Offen: Kosten und Weg.
- [ ] Bezahlen auf dem iPhone: Ungeprüft ist, ob die Bildschirmtastatur den Knopf zum Kassieren verdeckt.
      Einmal auf einem echten iPhone ansehen.
- [ ] Eigener Testserver bei netcup: Der Server-Test läuft in einer VM auf dem Entwicklungsrechner. Er
      prüft weder öffentliches DNS noch das echte Let's Encrypt. Ein kleiner Server ließe
      sich vor jedem Lauf per REST-API neu aufsetzen (`POST /api/v1/servers/{serverId}/image`). Der
      [VPS Lite 1](https://www.netcup.com/de/server/vps-lite) kostet 5,86 € im Monat (Stand Dezember 2026).
- [ ] DSFinV-K 3.0: Der Export folgt der DSFinV-K 2.4. Version 3.0 gilt für Aufzeichnungen nach dem
      31.12.2028 und ist nach dem 31.12.2027 wahlweise anwendbar (BMF 30.10.2026). 2.4 gegen 3.0
      abgleichen, Einstieg ist der Änderungsnachweis. Danach ein PRD für die Migration schreiben.
      Wer 3.0 vor dem 1.1.2029 nutzt, muss ab da auch den neuen AEAO zu § 146a anwenden. Beides zusammen umstellen.
- [ ] Devcontainer: Image und Features folgen dem Handbuch, ein Build damit steht aus. Einmal bauen und
      `make check-all` darin laufen lassen.
