# Alt-Tab Tax

**Du spielst. Dein Agent baut. PowerShell sitzt am Katzentisch.**

[Downloads für Windows, macOS und Linux](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agentenregeln](../AGENTS.md) · [Technik und Tests](../README.md)

## Passende Version auswählen

| System | Paket | Fokusschutz |
| --- | --- | --- |
| Windows | x64, ZIP | Eigener unsichtbarer Win32-Desktop und ein Prozessjob pro Aufruf |
| macOS | Apple Silicon (ARM64) oder Intel (x64), tar.gz | Separate Prozesssitzung. Ein Profil beschränkt den Kontakt zu WindowServer und Launch Services und blockiert die Systemprogramme `open` und `osascript` |
| Linux | x64 oder ARM64, tar.gz | Separate Prozesssitzung, privates Laufzeitverzeichnis und keine geerbte Verbindung zu X11, Wayland oder dem D-Bus der Sitzung |

Auf macOS und Linux sind CLI-Programme und Headless-Modi vorgesehen. Ein zweiter grafischer Desktop entsteht dabei nicht. macOS benötigt das [als veraltet gekennzeichnete sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). Wenn das Profil fehlschlägt, gibt es keinen ungeschützten Ersatzstart. Die Downloads haben keine Herausgebersignatur und die Mac-Builds sind nicht notarisiert. Alternativ kannst du [aus dem Quellcode bauen](../README.md#build-and-test).

Nach dem Entpacken auf macOS oder Linux im Paketordner ausführen.

```sh
./taxfree --check
./taxfree --timeout 30s -- /bin/echo focus-ok
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

## Einrichtung

1. Trage den tatsächlichen absoluten Programmpfad in der [Codex-Konfiguration](https://developers.openai.com/codex/mcp/) des Projekts ein. Ersetze den Windows-Pfad auf dem Mac zum Beispiel durch `/Users/alex/.local/bin/taxfree`, auf Linux durch `/home/alex/.local/bin/taxfree`.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

2. Ergänze die vorhandene Projektanleitung um die Regeln aus [AGENTS.md](../AGENTS.md). Starte eine neue Agentensitzung. Prüfe im Werkzeugprotokoll, dass **jeder** Programmstart über `run_quiet` läuft. Auch Unteragenten müssen diese Regel kennen.
3. Unter Windows misst `.\taxfree.exe --check 2>&1 | Out-String` in einer bereits geöffneten PowerShell zwölf Fokusversuche. Teste außerhalb einer Runde und wechsle während der Messung das Fenster nicht. Erwartet wird `foreground_changes=0`. Unter macOS und Linux prüft `taxfree --check` die Startumgebung ohne Fenster. Es misst dort keine Fokuswechsel.

Der Agent startet taxfree direkt. Wenn er zuerst ein sichtbares Terminal öffnet, kommt der Schutz zu spät. Beim Ende des Hauptprozesses oder nach einem Timeout räumt taxfree unter Windows den Job und unter macOS und Linux die ursprüngliche Prozessgruppe auf. Abgekoppelte Unix-Prozesse können weiterlaufen. Das Zeitlimit beträgt standardmäßig zehn Minuten.

## Grenzen

Die Regeln in Markdown lenken den Agenten. Sie erzwingen keine systemweite Sperre. Ein bestehender Browser, ein anderer Dienst, Systemdialoge und ungeschützte Werkzeugaufrufe können weiterhin stören. Nutze Hintergrundmodi und getrennte Browserprofile. Vermeide Programme, die eine Eingabe oder Administratorrechte verlangen.

Der MCP-Server arbeitet lokal mit den Rechten des aufrufenden Kontos und kann beliebige Programme ausführen. Verbinde ihn nur mit vertrauenswürdigen Clients. Bestehende Berechtigungsprüfungen müssen aktiv bleiben.
