# Scriptorium v0.2.0 · Kompass

## Benutzung

- Bestehendes Dashboard `/` bleibt unverändert erreichbar; Kompass ist `/kompass`.
- Im Kompass morgens aus aktueller Woche und frischem iCal-Snapshot einen lokalen Entwurf bilden. Energie und Tageslast selbst wählen. Die Lernblockmatrix bleibt erhalten; Zeitfenster und konkrete Lernziele kommen aus deinem Wochenplan und dem importierten Kalender. Sonntage, Pausen und die Erholungsgrenze werden angezeigt. Vor der Bestätigung Änderungen und Überschneidungen prüfen.
- Aktuelle Lage: Kalenderdaten nur, wenn der Snapshot für heute und nicht älter als 24 h ist. Der iCal-Feed ist nur ein Kalender. Fehlende Verpflichtungen selbst in der Wochenplanung/Entwurf ergänzen. Ein externer Eintrag, der seit dem lokalen Plan geändert wurde, wird sichtbar gemacht. Kein stilles Überschreiben der bestätigten Planung.
- Reorientierung: Energie und Situation auswählen. Vorschläge sind keine neuen Aufgaben. Änderungen am lokalen Tagesplan ausdrücklich bestätigen. Abends einen ersten PC-Schritt speichern; mittags zuerst Chunky, dann Essen, dann Ruhe. Lesezeichen sind auch ohne bestätigten Tagesplan speicherbar.
- Akademie: Semesterplanung und Wochenblöcke, freiwilliger Lernstand (Soll, Bearbeitung, Kompetenz mit Beleg), Wiederholungen und Ressourcen. Der Wochenblock wird beim Tagesentwurf anhand seines Datums übernommen.
- Gleichgewicht: originaler Moodactyl CSV-Export oder JSON v3. Fehlende Werte bleiben unbekannt. Wiederholte Importe werden dedupliziert. JSON nutzt UUID und lastTouchedAt; CSV ohne UUID kann bei mehreren Änderungen in derselben Minute mehrdeutig sein. Diese Fälle werden nicht überschrieben und gezählt. CSV `date` ist bereits der logische 04:00-Tag; JSON berechnet ihn aus Zeitstempel und IANA-Zeitzone. Die reale Verteilung sensorischer/emotionaler Zustände, Tagesprofile, Wochen, Grundbedürfnisse, lokale Kalenderdaten, Planstatus und freiwillige Wirkung von Maßnahmen werden angezeigt. Historie des importierten Kalenders entsteht ab diesem Upgrade, keine rückwirkend erfundenen Daten. Es wird keine Kausalität behauptet.
- Fundament: Mahlzeiten und einfache Alternativen, als knapp/fehlend markierte Vorräte als Einkaufsliste, Haushalt/Pflege, Chunky, Verwaltungsakten und Finanz-Verweise. Habitica-Dailies bleiben in Habitica; ODS bleibt in Nextcloud maßgeblich.
- Freiraum: freiwillige Ideen, Hobby-Lesezeichen und Kontakte; keine Hobby-Pflichten. Werkstatt: Projekte, Fokus, Zusammenarbeit, Erkenntnisregal und tatsächliche Meilensteine, keine zweite XP-Währung.
- Daten & Hilfe: kompakten Kontext als Text exportieren und bei Bedarf in Fennix/ChatGPT einfügen. Vollständiges lokales JSON-Backup enthält auch sensible Moodactyl-Informationen. Es ist nicht dasselbe wie die SQLite-Sicherung (die zusätzlich den Sync-Verlauf enthält). Ein Import eines Kompass-Backups ist eine ausdrücklich bestätigte Ersetzung der lokalen Daten.

## Externe Systeme

Das Dashboard verändert **keine** Google-Calendar-Termine oder Habitica-Aufgaben. Der bestehende eigenständige CLI-Sync und seine `apply`/`deleteStale`-Einstellungen bleiben unverändert. Ein lokal bestätigter Plan ist kein extern bestätigter Plan. Kalenderänderungen können nach dem Export des Kontexts weiterhin gemeinsam in ChatGPT vorgenommen werden, nachdem du sie ausdrücklich bestätigt hast. Die drei bestehenden automatischen Fennix-Briefings (06:31, 15:16, 20:16 Europe/Berlin) laufen weiter; keine Änderung ihrer Auslöser. Die lokale Oberfläche ist jederzeit verfügbar.

Der automatische private Wochenbericht wird sonntags 18:00 Uhr (Europe/Berlin) durch `scriptorium-report.timer` gespeichert, bei nachgeholtem Start die zuletzt abgeschlossene Woche. Ausgabe `/var/lib/scriptorium/reports/week-YYYY-MM-DD.txt`, Modus 0600. Keine Benachrichtigung oder Übertragung an KI. Derselbe Bericht kann jederzeit in der Gleichgewicht-Ansicht als Text heruntergeladen werden.

## Optional: automatischer Moodactyl-Dateiimport

Der Import läuft nur dann automatisch, wenn du einen privaten Transport des Exports zum Server eingerichtet **und** die Funktion aktiviert hast. Der Timer importiert die aktuelle CSV-/JSON-Datei, erfindet aber keinen Smartphone-Upload. Aktiviere z.B. in deinem vorhandenen `services.scriptorium`-Block:

```nix
moodactylImport = {
  enable = true;
  file = "/srv/data/moodactyl-inbox/export.json";
};
```

Pfad muss für den Dienstbenutzer `scriptorium` lesbar sein, ohne öffentliche Freigabe. Exportdatei atomar ersetzen (z.B. temporäre Datei und rename), damit der Timer keinen halben Export liest. JSON v3 ist für wiederholte Übertragung stabiler. `scriptorium-moodactyl-import.timer` prüft alle 15 Minuten, Server importiert ausschließlich über Loopback; unveränderte Datensätze verursachen keine neue Speicherung. Bei Konflikten bleibt der lokale Zustand erhalten und der nächste Lauf kann neu versuchen. Die Android-App wird in diesem Upgrade nicht verändert; Einrichtung des externen Exporttransports ist noch erforderlich. Der manuelle Import über die Oberfläche ist sofort verfügbar.

## Sicherheit

Nur über deinen privaten Tailnet-Zugang betreiben. Nicht per Tailscale Funnel oder öffentliche Ports freigeben. Die Datenbank enthält persönliche Studien-, Gesundheits- und Verwaltungsdaten. Kein KI-API-Key, keine externen Skripte oder Telemetrie. Neue SQLite-Tabellen `kompass_state` und `kompass_calendar`, alte Snapshot-Tabelle bleibt erhalten. Der lokale API-Schreibzugriff setzt einen SameSite-Strict-Session-Cookie plus CSRF-Header voraus; kein CORS. Optimistische Revision verhindert unbemerktes Überschreiben durch zwei Browser oder den optionalen Dateimport. Private Daten nicht in das Git-Repository kopieren. Das Anwendungslimit für den lokalen Zustand liegt bei ca. 8 MiB; bei sehr großen Moodactyl-Historien nicht den bestehenden Zustand überschreiben, sondern sichere Backups behalten und ein Upgrade erarbeiten.

## Noch gezielt offen

- Direkter Google-Calendar-Schreibzugriff aus dem Homeserver braucht eine autorisierte OAuth-Integration und einen geprüften Kalenderumfang; der geheime iCal-Link ist nur lesend. Dadurch ist noch keine bidirektionale Google-Calendar-/Kompass-Änderung verfügbar.
- Nextcloud-ODS-Datenstruktur und WebDAV-Zugang sind noch nicht freigegeben. Keine lesende/ändernde Tabellenintegration vor Prüfung der tatsächlichen Datei und Backups.
- Die automatische Moodactyl-Dateiübernahme unterstützt einen bereitgestellten Export, aber der Android-Transport ist nicht konfiguriert.
- Keine KI-API eingebaut, keine automatische ChatGPT-Verbindung zum privaten Tailnet. Die bestehende Google-Calendar-Anbindung und manuelle Kontextübergabe bleiben die Brücke.
- Die lokale Version unterstützt alle Bereiche mit den beschriebenen Funktionen; es ist keine fertige Live-Integration aller externen Anbieter und keine zweite vollständige Habitica-App.
