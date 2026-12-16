# Alt-Tab Tax

**Du spielst. Dein Agent baut. PowerShell sitzt am Katzentisch.**

[Windows-Download](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agentenregeln](../AGENTS.md) · [Technik und Tests](../README.md)

## Einrichtung

1. Entpacke die ZIP-Datei in einen festen Ordner. Trage den tatsächlichen Pfad zur EXE in der [Codex-Konfiguration](https://developers.openai.com/codex/mcp/) des Projekts ein.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

2. Ergänze die vorhandene Projektanleitung um die Regeln aus [AGENTS.md](../AGENTS.md). Starte eine neue Agentensitzung. Prüfe im Werkzeugprotokoll, dass **jeder** Programmstart über `run_quiet` läuft. Auch Unteragenten müssen diese Regel kennen.
3. Teste außerhalb einer Runde in einer bereits geöffneten PowerShell mit `.\taxfree.exe --check 2>&1 | Out-String`. Während der Messung das Fenster nicht wechseln. Erwartet werden zwölf Versuche und `foreground_changes=0`.

Der Agent startet die EXE direkt. Wenn er zuerst ein sichtbares Terminal öffnet, kommt der Schutz zu spät. Die EXE trennt neu gestartete Fenster vom Eingabe-Desktop und beendet übrig gebliebene Prozesse des Jobs beim Ausstieg. Das Zeitlimit beträgt standardmäßig zehn Minuten.

## Grenzen

Die Regeln in Markdown lenken den Agenten. Sie erzwingen keine systemweite Sperre. Ein bestehender Browser, ein anderer Dienst, Systemdialoge und ungeschützte Werkzeugaufrufe können weiterhin stören. Nutze Hintergrundmodi und getrennte Browserprofile. Vermeide Programme, die eine Eingabe oder Administratorrechte verlangen.

Der MCP-Server arbeitet lokal mit den Rechten des aufrufenden Kontos und kann beliebige Programme ausführen. Verbinde ihn nur mit vertrauenswürdigen Clients. Bestehende Berechtigungsprüfungen müssen aktiv bleiben.
