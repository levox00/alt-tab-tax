# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Español](es.md) · [Português (Brasil)](pt-BR.md) · **Français**

**Tu joues le duel. Ton agent compile. PowerShell reste sur le banc.**

`taxfree` exécute des commandes en arrière-plan sous Windows, macOS et Linux. Il renvoie la sortie et le code de retour au programme appelant. Un seul exécutable fournit l’interface en ligne de commande et le serveur MCP local.

[Téléchargements](https://github.com/levox00/alt-tab-tax/releases/latest) · [Consignes pour l’agent](../AGENTS.md) · [Fonctionnement et tests (en anglais)](../README.md)

Depuis la **version 0.4.0**, la ligne de commande et le serveur MCP sont écrits en Rust. Les paquets prêts à l’emploi ne nécessitent aucune installation de Rust. Pour mettre à jour, décompresse l’archive vérifiée dans un nouveau dossier, modifie le chemin de l’exécutable dans la configuration MCP existante et redémarre le client. Vérifie le chemin et la version avec `taxfree_status`.

## Installation

Colle ce message dans ton agent et choisis le périmètre et le mode en une seule réponse.

```text
Configure Alt-Tab Tax. Pose les deux questions dans un seul message et attends mes deux réponses.
Où faut-il l’activer ?
1. Dans tous mes projets avec ce client
2. Uniquement dans le projet en cours, à partir de sa racine
3. Dans un dossier précis. Demande-moi son chemin et si je veux inclure
   les dépôts Git imbriqués.

Quel mode faut-il utiliser ?
- Auto (recommandé) utilise directement Taxfree MCP. Le lanceur Taxfree de confiance
  est permis uniquement si MCP est absent dès le départ et si les règles l’autorisent.
- Strict exige Taxfree MCP. S’il manque, arrête-toi et signale-le sans autre tentative.
Dans les deux modes, corrige les erreurs ordinaires des tests autorisés et relance-les
en isolation sans redemander mon accord. Arrête-toi si le lancement ou l’isolation échoue.
Transmets ces règles aux sous-agents. Utilise setup.mjs avec --mode auto ou --mode strict
selon mon choix ou intègre les règles à la main. Garde les consignes plus strictes.

Avant ma réponse, n’utilise aucun outil, ne télécharge et ne modifie rien.
Ensuite, suis le guide d’installation manuelle de cette page.
https://github.com/levox00/alt-tab-tax#install
Télécharge la version adaptée à mon système et à mon processeur. Vérifie
la somme de contrôle avant l’extraction. Configure le serveur MCP taxfree
et intègre les règles de protection du focus dans le périmètre choisi.
Conserve les paramètres, autorisations et règles en place. Évite les doublons.
Si le client ne permet pas de respecter exactement ce périmètre, consulte-moi
avant toute modification. Indique les chemins modifiés et teste run_quiet
avec focus-ok dans le périmètre choisi. S’il faut d’abord redémarrer le client,
explique-moi comment terminer le test.
```

<details>
<summary><strong>🛠️ Installation manuelle · Téléchargements, périmètre, configuration MCP et test</strong></summary>

### 1. Choisis ta version

| Système | Téléchargement | Protection du focus |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | Un bureau Win32 invisible et un objet de travail par exécution |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | Une session de processus distincte et un profil qui limite l’accès à WindowServer et à Launch Services et bloque `open` et `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | Session distincte et répertoire d’exécution privé. Le processus n’hérite pas des adresses de X11, de Wayland ou du bus de session D-Bus |

Sous macOS et Linux, utilise la ligne de commande ou le mode sans interface graphique. Le programme ne crée pas de deuxième bureau graphique. macOS exige l’utilitaire obsolète [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). Si le système refuse le profil, le lancement s’arrête. Les exécutables sont distribués sans signature de l’éditeur et les versions macOS ne sont pas notariées par Apple. Tu peux aussi [compiler à partir des sources](../README.md#build-and-test).

Télécharge [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) dans la même version. Avant d’extraire l’archive, compare son empreinte avec celle de la ligne qui porte exactement le même nom de fichier. Si les valeurs diffèrent, arrête l’installation.

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` Extrais le ZIP dans un emplacement fixe, par exemple `C:\Tools\AltTabTax`.
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (sur Intel, remplace arm64 par x64).
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` (sur ARM64, remplace x64 par arm64).

Sous macOS et Linux, exécute les commandes suivantes dans le dossier où tu as extrait l’archive.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. Choisis le périmètre

Un même exécutable peut servir à plusieurs projets. Dans [Codex](https://developers.openai.com/codex/mcp/), choisis une ligne du tableau et utilise les deux fichiers indiqués.

| Périmètre | Consignes de l’agent | Configuration MCP |
| --- | --- | --- |
| Tous tes projets | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| Projet en cours uniquement | `<projet>/AGENTS.md` | `<projet>/.codex/config.toml` |
| Dossier précis | `<dossier>/AGENTS.md` | `<dossier>/.codex/config.toml` |

Si tu as défini `CODEX_HOME`, utilise ce chemin à la place de `~/.codex`. Codex ne charge la configuration locale que pour les projets de confiance. Démarre la session dans le dossier choisi. Les dépôts Git imbriqués peuvent avoir leur propre racine et ignorer les fichiers des dossiers parents. Configure séparément chaque dépôt à inclure. Pour limiter le périmètre, vérifie d’abord si des règles globales s’appliquent déjà.

### 3. Connecte ton agent

Intègre les règles du fichier [AGENTS.md](../AGENTS.md) de ce dépôt au fichier de consignes choisi. Si [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/) est prioritaire à cet emplacement, modifie ce fichier. Préserve les consignes et les paramètres d’approbation existants.

Ajoute une seule fois la section ci-dessous ou mets à jour la section existante. Donne à `command` le chemin absolu de l’exécutable (par exemple `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`). Pour les autres clients MCP, configure un serveur stdio local avec le même exécutable et le même argument dans le périmètre choisi.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. Teste la connexion

Ouvre une nouvelle session dans le dossier choisi et demande à l’agent d’appeler **taxfree → run_quiet** avec les arguments de ton système. Vérifie que le résultat contient `exit_code: 0` et que la sortie standard contient `focus-ok`. Consulte le journal des outils pour confirmer que l’appel est direct. Un terminal ouvert au préalable peut encore prendre le focus.

**macOS / Linux**

```json
{"program":"/bin/echo","args":["focus-ok"],"timeout_ms":5000}
```

**Windows**

```json
{"program":"cmd.exe","args":["/d","/s","/c","echo focus-ok"],"timeout_ms":5000}
```

</details>

## Smart Output

Avec MCP, `run_quiet` regroupe les lignes répétitives des compilations et tests reconnus. Vérifiez `exit_code` et `truncated`. Utilisez `output_mode: "raw"` pour le code, le JSON et les différences. La sortie de la CLI reste intacte.

Activez `retain_output: true` pour relire les journaux sans données sensibles avec `read_output`. La mémoire conserve au plus quatre exécutions pendant dix minutes, avec une limite de 4 Mio par flux. `delta_from` compare deux exécutions de la même commande. `--check-quiet` vérifie l’isolation sans ouvrir de fenêtre.

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## Vérifie le focus

Sous Windows, en dehors d’une partie, exécute `.\taxfree.exe --check 2>&1 | Out-String` dans une fenêtre PowerShell déjà ouverte. La fenêtre de test tente de prendre le focus 12 fois. Ne change pas de fenêtre pendant le test. Le résultat attendu est `foreground_changes=0`. Sous macOS et Linux, `taxfree --check` vérifie l’environnement d’exécution sans mesurer les changements de focus.

L’agent doit lancer taxfree directement. Lorsque le processus principal se termine ou que le délai expire, taxfree arrête les processus de l’objet de travail sous Windows et ceux du groupe d’origine sous macOS et Linux. Les processus Unix détachés du groupe peuvent rester actifs. Le délai par défaut est de 10 minutes.

## Limites

Les consignes Markdown guident l’agent sans verrouiller le focus à l’échelle du système. Un navigateur déjà ouvert, un service, une boîte de dialogue système ou un outil qui contourne taxfree peut encore t’interrompre. Utilise le mode en arrière-plan et des profils de navigateur distincts. Évite les programmes qui demandent une intervention ou des droits d’administration.

Le serveur MCP local peut exécuter tout programme avec les droits de ton compte. Connecte uniquement des clients de confiance et conserve les contrôles d’autorisation existants.
