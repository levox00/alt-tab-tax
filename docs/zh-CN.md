# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · **简体中文** · [日本語](ja.md) · [한국어](ko.md) · [Español](es.md) · [Português (Brasil)](pt-BR.md) · [Français](fr.md)

**你负责打赢这局，智能体负责编译。PowerShell 先坐冷板凳。**

`taxfree` 让智能体在 Windows、macOS 和 Linux 上后台运行命令，并将输出和退出码返回给调用方。一个可执行文件同时提供命令行工具和本地 MCP 服务器。

[下载](https://github.com/levox00/alt-tab-tax/releases/latest) · [智能体规则](../AGENTS.md) · [技术说明与测试（英文）](../README.md)

从 **0.4.0 版**开始，命令行工具和 MCP 服务器均使用 Rust 编写。使用预编译包无需安装 Rust。升级时，请将校验过的压缩包解压到新文件夹，更新现有 MCP 配置中的可执行文件路径，然后重启客户端。通过 `taxfree_status` 确认路径和版本。

## 安装

把下面的提示词复制给编程智能体，一次选好生效范围和模式。

```text
请配置 Alt-Tab Tax。在同一条消息里提出以下两个问题，等我回答完两项再操作。
在哪个范围内启用？
1. 全局，适用于此客户端中的所有项目
2. 仅当前项目，以项目根目录为准
3. 指定目录，请询问目录路径以及是否包含嵌套的 Git 仓库

使用哪种模式？
- 自动（推荐）直接使用 Taxfree MCP。仅当最初就没有 MCP 且现有规则允许时，才可使用受信任的 Taxfree 启动器。
- 严格模式只允许 Taxfree MCP。若不可用，停止并报告，不尝试替代方式。
两种模式下，已获授权的测试出现普通错误时，直接修复并以相同方式隔离重测，无需再次询问。
启动或隔离失败时停止，并将相同规则传达给子智能体。
根据我的选择使用 setup.mjs 的 --mode auto 或 --mode strict 参数，或手动合并相应规则。
保留更严格的现有规则。

在我回答之前，不要调用工具、下载文件或修改任何内容。
收到回答后，请按照以下页面中的手动安装步骤操作。
https://github.com/levox00/alt-tab-tax#install
下载与我的操作系统和 CPU 架构匹配的安装包，解压前先核对校验和。
仅在选定范围内配置 taxfree MCP 服务器并合并焦点保护规则。
保留已有设置、权限和规则，避免重复添加。如果客户端无法严格限定范围，先问我再修改。
列出修改过的文件路径，并在选定范围内用 run_quiet 测试 focus-ok。
如果需要先重启客户端，请告诉我如何完成测试。
```

<details>
<summary><strong>🛠️ 手动安装 · 下载、选择范围、配置 MCP 和测试</strong></summary>

### 1. 选择适合系统的版本

| 系统 | 下载 | 如何避免抢占焦点 |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | 每次调用都使用独立的隐藏 Win32 桌面和作业对象 |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | 独立的进程会话。沙盒配置限制对 WindowServer 和 Launch Services 的访问，并阻止执行 `open` 和 `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | 独立的进程会话和私有运行时目录，不继承 X11、Wayland 和会话 D-Bus 的地址 |

在 macOS 和 Linux 上，请使用命令行工具或无头模式。系统不会创建第二个图形桌面。macOS 依赖已弃用的 [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7)。若系统拒绝加载沙盒配置，启动器会停止。发布的程序没有发布者签名，macOS 版本也未经 Apple 公证。你也可以[从源码构建](../README.md#build-and-test)。

下载同一版本的 [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt)。解压前，按完整文件名找到对应条目并核对压缩包的 SHA-256 值。若不一致，请停止安装。

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` 校验通过后解压到固定位置，例如 `C:\Tools\AltTabTax`。
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` （Intel 芯片请将文件名中的 arm64 改为 x64）
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` （ARM64 设备请将文件名中的 x64 改为 arm64）

在 macOS 或 Linux 上，解压后进入解压目录，运行以下命令。

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. 选择生效范围

多个项目可以共用一个可执行文件。在 [Codex](https://developers.openai.com/codex/mcp/) 中，从下表选择一行，同时配置规则和 MCP。

| 范围 | 智能体规则 | MCP 配置 |
| --- | --- | --- |
| 当前用户的所有项目 | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| 仅当前项目 | `<项目根目录>/AGENTS.md` | `<项目根目录>/.codex/config.toml` |
| 指定目录 | `<目录>/AGENTS.md` | `<目录>/.codex/config.toml` |

如果设置了 `CODEX_HOME`，请用它替代 `~/.codex`。Codex 只加载受信任项目的本地配置。请在选定目录中启动会话。嵌套的 Git 仓库可能有自己的项目根目录，因而跳过上层配置。请分别配置需要包含的仓库。设置局部范围时，先检查是否已有全局规则生效。

### 3. 连接智能体

将本仓库 [AGENTS.md](../AGENTS.md) 中的焦点保护规则合并到选定的规则文件中。如果该位置的 [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/) 优先生效，请修改该文件。保留现有规则和审批设置。

在所选配置文件中添加或更新下方配置段，确保只出现一次。将 `command` 设为可执行文件的绝对路径（例如 `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`）。其他 MCP 客户端也可在相同范围内使用同一程序和参数配置本地 stdio 服务器。

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. 测试连接

在选定目录中开启新会话，让智能体使用下方对应平台的参数调用 **taxfree → run_quiet**。预期结果为 `exit_code: 0`，标准输出包含 `focus-ok`。检查工具日志，确认智能体直接调用该工具。预先打开的终端仍可能抢占焦点。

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

在 MCP 中，`run_quiet` 会合并常见构建和测试中的重复输出。请检查 `exit_code` 和 `truncated`。读取代码、JSON 和差异时请用 `output_mode: "raw"`。命令行输出保持不变。

对于不含敏感信息的日志，可设置 `retain_output: true`，随后通过 `read_output` 分页读取。内存中最多保留四次运行记录，最长十分钟，每个输出流上限为 4 MiB。`delta_from` 会重新运行同一命令并显示变化。`--check-quiet` 可在不开窗的情况下检查隔离。

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## 检查焦点

在 Windows 上，请在游戏结束后，在已打开的 PowerShell 中运行 `.\taxfree.exe --check 2>&1 | Out-String`。测试窗口会尝试获取焦点 12 次。期间不要切换窗口，预期结果为 `foreground_changes=0`。在 macOS 和 Linux 上，`taxfree --check` 只检查启动环境，不测量焦点变化。

智能体应直接启动 taxfree。主进程退出或超时后，Windows 会清理作业中的进程，macOS 和 Linux 会清理原进程组。已脱离进程组的 Unix 进程可能继续运行。默认超时时间为 10 分钟。

## 使用限制

Markdown 规则用于指导智能体，无法在系统层面阻止所有焦点切换。已运行的浏览器、系统对话框、其他服务和绕过启动器的工具仍可能干扰操作。请使用后台模式和独立的浏览器配置，避免需要交互或管理员权限的程序。

本地 MCP 服务器可以使用当前账户的权限运行任意程序。请仅连接受信任的客户端，并保留现有的权限检查。
