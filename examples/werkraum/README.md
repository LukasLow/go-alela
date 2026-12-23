# Werkraum

Ein lokales Aufgabenboard auf Deutsch. Alela rendert die Seiten auf dem Server. HTML-Formulare verwalten Aufgaben und Projekte, während Server-Sent Events geöffnete Tabs auf dem aktuellen Stand halten.

Aus dem Repository-Stammverzeichnis starten:

```sh
go run ./cmd/alela build -o /tmp/alela-werkraum ./examples/werkraum
WERKRAUM_DATA_DIR="$PWD/werkraum-daten" /tmp/alela-werkraum -addr 127.0.0.1:8080
```

[Bildschirm im Browser öffnen](http://127.0.0.1:8080). Der Arbeitsbereich startet mit Beispielaufgaben. In der Aufgabenmaske lässt sich der Status per Tastatur ändern. Karten können im Desktopbrowser auch zwischen Spalten gezogen werden. Die Browser-Erweiterungen für Live-Updates und Ziehen verwenden eine statische JavaScript-Datei.

Werkraum speichert den Zustand in `board.json` unter `WERKRAUM_DATA_DIR`. Ohne die Variable verwendet der Server den Ordner `werkraum` im Benutzerkonfigurationsverzeichnis des Betriebssystems. Verwende pro Datenverzeichnis einen Serverprozess. Das Beispiel bindet standardmäßig an die Loopback-Adresse und verwendet einen gemeinsamen Arbeitsbereich ohne Benutzerkonten.
