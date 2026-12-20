# Alt-Tab Tax

[English](../README.md) · **Deutsch** · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Español](es.md) · [Português (Brasil)](pt-BR.md) · [Français](fr.md)

**Du spielst. Dein Agent baut. PowerShell sitzt am Katzentisch.**

[**Installation**](#installation) · [Downloads](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agentenregeln](../AGENTS.md) · [Technik und Tests](../README.md)

Seit **Version 0.4.0** laufen die Kommandozeile und der MCP-Server mit Rust. Die fertigen Pakete enthalten alles, was du für den Launcher brauchst. Beim Update das geprüfte Archiv in einen neuen Ordner entpacken, den Programmpfad im bestehenden MCP-Eintrag ändern und den Client neu starten. Prüfe mit `taxfree_status` den Pfad und die Version.

## Installation

Seit Version 0.4.1 kannst du beim Einrichten zwischen **Auto** und **Strikt** wählen. Beide Modi erlauben die Korrektur und erneute isolierte Ausführung beauftragter Tests. Bei fehlgeschlagener oder unklarer Isolation stoppt der betroffene Start. Bestehende Freigaben, Pausen und die Begrenzung auf einzelne Versuche bleiben verbindlich. Der Modus steuert die Anweisungen für den Agenten. Der Client kann weiterhin Freigaben verlangen.

Für die [manuelle Installation](../README.md#install) wählst du beim Setup `--mode auto` oder `--mode strict`. Ohne Angabe bleibt der bisherige Modus erhalten. Bei einer Neuinstallation ist Auto voreingestellt.

**Dein Agent übernimmt das Setup.** Wähle in einer Antwort, wo und wie Taxfree arbeiten soll.

```text
Richte Alt-Tab Tax ein. Stell beide Fragen in einer Nachricht und warte auf beide Antworten.
Wo soll Taxfree gelten?
1. Global – für alle meine Projekte in diesem Client
2. Nur für das aktuelle Projekt – ab dem Projektstamm
3. Für einen bestimmten Ordner – frag nach dem Pfad und ob verschachtelte
   Repos dazugehören sollen

Welcher Modus soll gelten?
- Auto (empfohlen) nutzt Taxfree-MCP direkt. Nur wenn MCP von Anfang an fehlt
  und die Regeln es erlauben, darf der geprüfte Taxfree-Helfer übernehmen.
- Strikt erlaubt nur Taxfree-MCP. Wenn es fehlt, anhalten und melden. Kein Ersatzweg.
In beiden Modi normale Testfehler im Auftrag ohne Rückfrage korrigieren und erneut
isoliert testen. Bei Start- oder Isolationsfehlern stoppen. Das gilt auch für Unteragenten.
Nutze je nach Wahl setup.mjs mit --mode auto oder --mode strict oder übernimm die
passenden Regeln manuell. Strengere Vorgaben bleiben bestehen.

Nutze vor meiner Antwort keine Tools, lade nichts herunter und ändere nichts.
Folge dann der manuellen Anleitung in https://github.com/levox00/alt-tab-tax#install
Lade das Paket für mein System und meine CPU. Prüfe vor dem Entpacken die
Prüfsumme. Richte taxfree als MCP-Server ein und ergänze die Fokusregeln
nur im gewählten Bereich. Behalte Einstellungen und Berechtigungen bei.
Vermeide Duplikate. Kann der Client den Bereich nicht genau einhalten,
frag vor Änderungen nach. Nenne geänderte Pfade. Teste run_quiet mit focus-ok
im gewählten Bereich. Falls erst ein Neustart nötig ist, erklär mir den Test.
```

<details>
<summary><strong>🛠️ Manuelle Installation</strong> · Downloads, Geltungsbereich, MCP und Kurztest</summary>

### 1. Passende Version auswählen

| System | Download | Fokusschutz |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | Eigener unsichtbarer Win32-Desktop und ein Prozessjob pro Aufruf |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | Separate Prozesssitzung. Ein Profil beschränkt den Kontakt zu WindowServer und Launch Services und blockiert die Systemprogramme `open` und `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | Separate Prozesssitzung, privates Laufzeitverzeichnis und keine geerbte Verbindung zu X11, Wayland oder dem D-Bus der Sitzung |

Auf macOS und Linux sind CLI-Programme und Headless-Modi vorgesehen. Ein zweiter grafischer Desktop entsteht dabei nicht. macOS benötigt das [als veraltet gekennzeichnete sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). Wenn das Profil fehlschlägt, gibt es keinen ungeschützten Ersatzstart. Die Downloads haben keine Herausgebersignatur und die Mac-Builds sind nicht notarisiert. Alternativ kannst du [aus dem Quellcode bauen](../README.md#build-and-test).

Lade [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) aus demselben Release. Vergleiche vor dem Entpacken die Prüfsumme des **Archivs** mit dem Eintrag für den exakten Dateinamen. Brich bei einer Abweichung ab.

- **Windows** – Prüfe die ZIP-Datei in PowerShell mit `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256`. Entpacke sie zum Beispiel nach `C:\Tools\AltTabTax`.
- **macOS** – Nutze `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (bei Intel mit `x64`).
- **Linux** – Nutze `sha256sum alt-tab-tax-linux-x64.tar.gz` (bei ARM mit `arm64`).

Unter macOS und Linux führst du nach dem Entpacken im Paketordner diese Befehle aus.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. Geltungsbereich wählen

Eine Programmdatei reicht für mehrere Projekte. Wähle für [Codex](https://developers.openai.com/codex/mcp/) **eine Zeile** für die [Agentenregeln](https://developers.openai.com/codex/guides/agents-md/) und die MCP-Konfiguration.

| Bereich | Agentenregeln | MCP-Konfiguration |
| --- | --- | --- |
| Alle Projekte deines Kontos | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| Nur das aktuelle Projekt | `<Projekt>/AGENTS.md` | `<Projekt>/.codex/config.toml` |
| Bestimmter Ordner | `<Ordner>/AGENTS.md` | `<Ordner>/.codex/config.toml` |

Falls du `CODEX_HOME` gesetzt hast, ersetzt es `~/.codex`. Codex lädt die Projektkonfiguration nur in vertrauenswürdigen Projekten. Starte die Sitzung im gewählten Ordner. Verschachtelte Git-Repos können einen eigenen Projektstamm haben und übergeordnete Dateien überspringen. Richte jedes gewünschte Unter-Repo dann separat ein. Prüfe bei lokaler Einrichtung, ob bereits globale Regeln gelten.

### 3. Agenten verbinden

Ergänze die ausgewählte Anleitungsdatei um die [Fokusregeln](../AGENTS.md). Hat dort eine aktive `AGENTS.override.md` Vorrang, ergänze diese. Behalte vorhandene Anweisungen und Berechtigungen bei.

Ergänze oder aktualisiere den folgenden Abschnitt genau einmal in der gewählten Konfiguration. Setze bei `command` den **absoluten Pfad** ein, etwa `/Users/alex/.local/bin/taxfree` oder `/home/alex/.local/bin/taxfree`. Nutze bei anderen MCP-Clients denselben Programmaufruf als lokalen stdio-Server im gewünschten Bereich.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. Verbindung testen

Starte eine neue Agentensitzung im gewählten Ordner. Lass den Agenten **taxfree → run_quiet** mit den passenden Argumenten aufrufen. Erwarte `exit_code: 0` und `focus-ok` auf stdout. Prüfe im Werkzeugprotokoll, dass der Agent das Tool direkt nutzt. Ein vorgeschaltetes Terminal kann weiterhin den Fokus übernehmen.

**macOS und Linux**

```json
{"program":"/bin/echo","args":["focus-ok"],"timeout_ms":5000}
```

**Windows**

```json
{"program":"cmd.exe","args":["/d","/s","/c","echo focus-ok"],"timeout_ms":5000}
```

</details>

## Smart Output

Im MCP-Modus fasst `run_quiet` bei bekannten Builds und Tests Routinezeilen zusammen. Fehler bleiben möglichst mit Kontext sichtbar. Prüfe `exit_code` und `truncated`. Nutze `output_mode: "raw"` für Code, Diffs und JSON. Die CLI reicht Daten unverändert durch.

Mit `retain_output: true` kannst du nicht vertrauliche Ausgaben über `read_output` nachlesen. Bis zu vier Läufe bleiben für höchstens zehn Minuten im Arbeitsspeicher, maximal 4 MiB je Datenstrom. `delta_from` vergleicht einen erneuten Lauf desselben Befehls. `token_budget` begrenzt die Textmenge vorsichtig in UTF-8-Bytes.

`taxfree_status` prüft Version, Programm und Arbeitsverzeichnis ohne Prozessstart. `--check-quiet` prüft die Isolation ohne Testfenster.

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## Fokus prüfen

Unter Windows misst `.\taxfree.exe --check 2>&1 | Out-String` in einer bereits geöffneten PowerShell zwölf Fokusversuche. Teste außerhalb einer Runde und wechsle während der Messung das Fenster nicht. Erwartet wird `foreground_changes=0`. Unter macOS und Linux prüft `taxfree --check` die Startumgebung ohne Fenster. Es misst dort keine Fokuswechsel.

Der Agent startet taxfree direkt. Wenn er zuerst ein sichtbares Terminal öffnet, kommt der Schutz zu spät. Beim Ende des Hauptprozesses oder nach einem Timeout räumt taxfree unter Windows den Job und unter macOS und Linux die ursprüngliche Prozessgruppe auf. Abgekoppelte Unix-Prozesse können weiterlaufen. Das Zeitlimit beträgt standardmäßig zehn Minuten.

## Grenzen

Die Regeln in Markdown lenken den Agenten. Sie erzwingen keine systemweite Sperre. Ein bestehender Browser, ein anderer Dienst, Systemdialoge und ungeschützte Werkzeugaufrufe können weiterhin stören. Nutze Hintergrundmodi und getrennte Browserprofile. Vermeide Programme, die eine Eingabe oder Administratorrechte verlangen.

Der MCP-Server arbeitet lokal mit den Rechten des aufrufenden Kontos und kann beliebige Programme ausführen. Verbinde ihn nur mit vertrauenswürdigen Clients. Bestehende Berechtigungsprüfungen müssen aktiv bleiben.
