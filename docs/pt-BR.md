# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Español](es.md) · **Português (Brasil)** · [Français](fr.md)

**Você joga o x1. Seu agente compila. O PowerShell fica no banco.**

O `taxfree` executa comandos em segundo plano no Windows, macOS e Linux. Ele devolve a saída e o código de saída ao programa que o chamou. Um único executável inclui a interface de linha de comando e o servidor MCP local.

[Downloads](https://github.com/levox00/alt-tab-tax/releases/latest) · [Regras do agente](../AGENTS.md) · [Detalhes técnicos e testes (em inglês)](../README.md)

A partir da **versão 0.4.0**, a CLI e o servidor MCP são escritos em Rust. Os pacotes prontos dispensam a instalação do Rust. Para atualizar, extraia o arquivo verificado em uma nova pasta, altere o caminho do executável na configuração MCP existente e reinicie o cliente. Confira o caminho e a versão com `taxfree_status`.

## Instalação

Cole a mensagem no agente e escolha o escopo e o modo em uma só resposta.

```text
Configure o Alt-Tab Tax. Faça as duas perguntas em uma mensagem e aguarde as duas respostas.
Onde devo ativá-lo?
1. Em todos os meus projetos neste cliente
2. Somente no projeto atual, a partir da raiz do projeto
3. Em uma pasta específica. Pergunte o caminho e se quero incluir os
   repositórios aninhados.

Qual modo devo usar?
- Auto (recomendado) usa o Taxfree MCP diretamente. Só use o iniciador confiável
  do Taxfree se o MCP estiver ausente desde o início e as regras permitirem.
- Estrito exige o Taxfree MCP. Na ausência dele, pare e avise sem tentar outra via.
Nos dois modos, corrija falhas comuns nos testes autorizados e repita os testes
isolados sem pedir nova confirmação. Pare se a inicialização ou o isolamento falhar.
Passe as mesmas regras aos subagentes. Use setup.mjs com --mode auto ou --mode strict
conforme minha escolha ou integre as regras manualmente. Preserve as regras mais rígidas.

Antes da minha resposta, não use ferramentas, baixe arquivos nem faça alterações.
Depois, siga as instruções de instalação manual desta página.
https://github.com/levox00/alt-tab-tax#install
Baixe o pacote para meu sistema e processador. Confira o hash antes da extração.
Configure o servidor MCP taxfree e incorpore as regras de proteção do foco
apenas no escopo escolhido. Mantenha as configurações, permissões e regras
existentes. Evite duplicações. Se o cliente não oferecer esse escopo exato,
consulte-me antes de alterar qualquer coisa. Liste os caminhos alterados e
teste run_quiet com focus-ok no escopo escolhido. Se for preciso reiniciar
o cliente primeiro, explique como concluir o teste.
```

<details>
<summary><strong>🛠️ Instalação manual · Downloads, escopo, configuração do MCP e teste</strong></summary>

### 1. Escolha a versão

| Sistema | Download | Como o foco é protegido |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | Uma área de trabalho Win32 oculta e um objeto de trabalho por execução |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | Uma sessão de processos separada e um perfil que limita o acesso ao WindowServer e ao Launch Services e bloqueia `open` e `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | Sessão separada e diretório de execução privado. O processo não herda os endereços do X11, do Wayland nem do D-Bus da sessão |

No macOS e no Linux, use ferramentas de linha de comando ou o modo sem interface gráfica. O programa não cria uma segunda área de trabalho gráfica. O macOS exige o utilitário obsoleto [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). Se o sistema rejeitar o perfil, a execução é cancelada. Os binários não têm assinatura do desenvolvedor e as versões para macOS não foram notarizadas pela Apple. Você também pode [compilar a partir do código-fonte](../README.md#build-and-test).

Baixe [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) da mesma versão. Antes de extrair o pacote, compare o hash do arquivo compactado com o da linha que contém o nome exato do arquivo. Interrompa a instalação se os valores forem diferentes.

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` Extraia o ZIP para um local fixo, como `C:\Tools\AltTabTax`.
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (em processadores Intel, troque arm64 por x64).
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` (em ARM64, troque x64 por arm64).

No macOS e no Linux, execute estes comandos na pasta em que você extraiu o pacote.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. Escolha o escopo

Vários projetos podem usar o mesmo executável. No [Codex](https://developers.openai.com/codex/mcp/), escolha uma linha da tabela e use os dois arquivos indicados.

| Escopo | Regras do agente | Configuração do MCP |
| --- | --- | --- |
| Todos os seus projetos | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| Somente o projeto atual | `<projeto>/AGENTS.md` | `<projeto>/.codex/config.toml` |
| Pasta específica | `<pasta>/AGENTS.md` | `<pasta>/.codex/config.toml` |

Se você definiu `CODEX_HOME`, use esse caminho no lugar de `~/.codex`. O Codex só carrega configurações locais em projetos confiáveis. Inicie a sessão na pasta escolhida. Repositórios Git aninhados podem ter sua própria raiz e ignorar os arquivos das pastas superiores. Configure separadamente cada repositório que quiser incluir. Antes de limitar o escopo, verifique se já existem regras globais.

### 3. Conecte o agente

Incorpore as regras do arquivo [AGENTS.md](../AGENTS.md) deste repositório ao arquivo de instruções escolhido. Se [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/) tiver prioridade nesse local, edite esse arquivo. Preserve as instruções e as configurações de aprovação existentes.

Adicione a seção abaixo uma única vez ou atualize a existente. Defina `command` com o caminho absoluto do executável (por exemplo, `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`). Em outros clientes MCP, configure um servidor stdio local com o mesmo executável e argumento no escopo escolhido.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. Teste a conexão

Abra uma nova sessão na pasta escolhida. Peça ao agente que chame **taxfree → run_quiet** com os argumentos do seu sistema. Confira se o resultado contém `exit_code: 0` e a saída padrão contém `focus-ok`. Verifique no histórico de ferramentas se a chamada foi direta. Um terminal aberto antes da chamada ainda pode roubar o foco.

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

No MCP, `run_quiet` agrupa linhas repetitivas de compilações e testes conhecidos. Confira `exit_code` e `truncated`. Use `output_mode: "raw"` para código, JSON e diferenças. A CLI mantém a saída original.

Ative `retain_output: true` para consultar registros sem dados sensíveis com `read_output`. Até quatro execuções ficam na memória por no máximo dez minutos, com limite de 4 MiB por fluxo. `delta_from` compara execuções do mesmo comando. `--check-quiet` verifica o isolamento sem abrir janelas.

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## Verifique o foco

No Windows, fora de uma partida, execute `.\taxfree.exe --check 2>&1 | Out-String` em uma janela do PowerShell já aberta. A janela de teste tenta assumir o foco 12 vezes. Não troque de janela durante o teste. O resultado esperado é `foreground_changes=0`. No macOS e no Linux, `taxfree --check` verifica o ambiente de execução sem medir mudanças de foco.

O agente deve iniciar o taxfree diretamente. Quando o processo principal termina ou o tempo se esgota, o taxfree encerra os processos do objeto de trabalho no Windows e os do grupo original no macOS e no Linux. Processos Unix que saíram do grupo podem continuar ativos. O limite padrão é de 10 minutos.

## Limitações

As regras em Markdown orientam o agente sem bloquear mudanças de foco em todo o sistema. Navegadores abertos, serviços, caixas de diálogo do sistema e ferramentas que ignoram o taxfree ainda podem interromper você. Use modos de execução em segundo plano e perfis de navegador separados. Evite programas que peçam interação ou privilégios de administrador.

O servidor MCP local pode executar qualquer programa com as permissões da sua conta. Conecte apenas clientes confiáveis e mantenha as verificações de permissão ativas.
