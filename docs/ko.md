# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · **한국어** · [Español](es.md) · [Português (Brasil)](pt-BR.md) · [Français](fr.md)

**당신은 1대1에 집중하세요. 빌드는 에이전트가 맡고 PowerShell은 벤치에서 기다립니다.**

`taxfree`는 Windows, macOS, Linux에서 명령을 백그라운드로 실행하고 출력과 종료 코드를 호출자에게 돌려줍니다. 실행 파일 하나로 CLI와 로컬 MCP 서버를 모두 사용할 수 있습니다.

[다운로드](https://github.com/levox00/alt-tab-tax/releases/latest) · [에이전트 규칙](../AGENTS.md) · [작동 방식과 테스트(영어)](../README.md)

**0.4.0 버전**부터 CLI와 MCP 서버는 Rust로 작성되었습니다. 배포 패키지를 사용하면 Rust를 따로 설치할 필요가 없습니다. 업데이트할 때는 검증한 압축 파일을 새 폴더에 풀고 기존 MCP 설정에서 실행 파일 경로를 변경한 다음 클라이언트를 다시 시작하세요. `taxfree_status`로 경로와 버전을 확인하세요.

## 설치

아래 프롬프트를 에이전트에 붙여 넣고 적용 범위와 모드를 한 번에 선택하세요.

```text
Alt-Tab Tax를 설정해 주세요. 다음 두 질문을 한 메시지에 담아 묻고 두 답변을 모두 기다려 주세요.
어디에 적용할까요?
1. 전역 적용 – 이 클라이언트의 모든 프로젝트
2. 현재 프로젝트만 – 프로젝트 루트 기준
3. 특정 디렉터리 – 경로와 중첩된 Git 저장소의 포함 여부를 물어보세요.

어떤 모드를 사용할까요?
- 자동(권장)은 Taxfree MCP를 바로 사용합니다. 처음부터 MCP가 없고 기존 규칙이 허용할 때만
  신뢰할 수 있는 Taxfree 실행기를 사용할 수 있습니다.
- 엄격은 Taxfree MCP만 사용합니다. 사용할 수 없으면 중단하고 보고하세요.
두 모드 모두 허가된 테스트의 일반 오류는 재확인 없이 수정하고 같은 격리 방식으로 다시 테스트하세요.
실행이나 격리에 실패하면 중단하고 하위 에이전트에도 같은 규칙을 적용하세요.
선택에 따라 setup.mjs에 --mode auto 또는 --mode strict를 지정하거나 규칙을 직접 병합하세요.
더 엄격한 기존 규칙은 유지하세요.

답변 전에는 도구를 호출하거나 파일을 다운로드하거나 변경하지 마세요.
답변을 받으면 다음 페이지의 수동 설치 절차를 따르세요.
https://github.com/levox00/alt-tab-tax#install
운영체제와 CPU에 맞는 패키지를 받아 압축을 풀기 전에 체크섬을 확인하세요.
선택한 범위에만 taxfree MCP 서버를 설정하고 포커스 보호 규칙을 병합하세요.
기존 설정, 권한, 규칙을 유지하고 중복 항목을 만들지 마세요. 범위를 정확히 지정할 수
없으면 변경 전에 물어보세요. 변경한 경로를 알리고 선택한 범위에서 run_quiet으로
focus-ok를 테스트하세요. 먼저 재시작해야 한다면 테스트 방법을 알려 주세요.
```

<details>
<summary><strong>🛠️ 수동 설치 · 다운로드, 적용 범위, MCP 설정 및 테스트</strong></summary>

### 1. 시스템에 맞는 패키지 선택

| 운영체제 | 다운로드 | 포커스 보호 방식 |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | 호출할 때마다 별도의 숨겨진 Win32 데스크톱과 작업 개체를 생성 |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | 별도의 프로세스 세션 사용. 프로필로 WindowServer와 Launch Services 접근을 제한하고 `open`과 `osascript` 실행을 차단 |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | 별도의 프로세스 세션과 전용 런타임 디렉터리 사용. X11, Wayland, 세션 D-Bus 주소를 상속하지 않음 |

macOS와 Linux에서는 두 번째 그래픽 데스크톱을 만들지 않으므로 CLI 도구나 헤드리스 모드를 사용하세요. macOS에서는 지원 중단 예정인 [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7)가 필요합니다. 프로필을 적용할 수 없으면 실행을 중단합니다. 배포 파일에는 게시자 서명이 없으며 macOS 빌드는 Apple 공증을 받지 않았습니다. [소스에서 직접 빌드](../README.md#build-and-test)할 수도 있습니다.

같은 릴리스의 [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) 파일을 받으세요. 압축을 풀기 전에 파일 이름이 정확히 일치하는 항목을 찾아 압축 파일의 해시와 비교하세요. 일치하지 않으면 설치를 중단하세요.

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` 확인 후 `C:\Tools\AltTabTax` 등 고정된 경로에 압축을 푸세요.
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (Intel은 arm64를 x64로 변경)
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` (ARM64는 x64를 arm64로 변경)

macOS와 Linux에서는 압축을 푼 디렉터리에서 다음 명령을 실행하세요.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. 적용 범위 선택

여러 프로젝트에서 실행 파일 하나를 공유할 수 있습니다. [Codex](https://developers.openai.com/codex/mcp/)에서는 아래 표에서 한 행을 선택해 해당 규칙 파일과 MCP 설정 파일을 사용하세요.

| 범위 | 에이전트 규칙 | MCP 설정 |
| --- | --- | --- |
| 현재 사용자의 모든 프로젝트 | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| 현재 프로젝트만 | `<프로젝트루트>/AGENTS.md` | `<프로젝트루트>/.codex/config.toml` |
| 특정 디렉터리 | `<디렉터리>/AGENTS.md` | `<디렉터리>/.codex/config.toml` |

`CODEX_HOME`을 설정했다면 `~/.codex` 대신 해당 경로를 사용하세요. Codex는 신뢰하는 프로젝트에서만 프로젝트 설정을 불러옵니다. 선택한 디렉터리에서 세션을 시작하세요. 중첩된 Git 저장소는 별도의 루트를 사용해 상위 설정을 건너뛸 수 있습니다. 포함할 저장소마다 따로 설정하세요. 범위를 제한하려면 기존 전역 규칙도 확인하세요.

### 3. 에이전트 연결

이 저장소의 [AGENTS.md](../AGENTS.md)에 있는 포커스 보호 규칙을 선택한 지침 파일에 추가하세요. 해당 위치에서 [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/)가 우선하면 그 파일에 추가하세요. 기존 지침과 승인 설정은 유지하세요.

선택한 설정 파일에 아래 섹션을 한 번만 추가하거나 기존 섹션을 수정하세요. `command`에는 실행 파일의 절대 경로를 입력하세요(예시 경로 `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`). 다른 MCP 클라이언트에서는 같은 실행 파일과 인수로 선택한 범위에 로컬 stdio 서버를 설정하세요.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. 연결 테스트

선택한 디렉터리에서 새 세션을 시작하고 운영체제에 맞는 아래 인수로 **taxfree → run_quiet**을 호출하도록 요청하세요. `exit_code: 0`과 표준 출력의 `focus-ok`를 확인하세요. 도구 로그에서 직접 호출했는지도 확인하세요. 먼저 터미널을 열면 포커스를 빼앗길 수 있습니다.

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

MCP의 `run_quiet`은 지원하는 빌드와 테스트의 반복 출력을 묶어 보여 줍니다. `exit_code`와 `truncated`를 확인하세요. 코드, JSON, 변경 내역에는 `output_mode: "raw"`를 사용하세요. CLI 출력은 그대로 유지됩니다.

민감한 정보가 없는 로그는 `retain_output: true`로 보관하고 `read_output`으로 다시 읽을 수 있습니다. 스트림당 최대 4 MiB, 최근 실행 4개까지 최대 10분 동안 메모리에 보관합니다. `delta_from`은 같은 명령을 다시 실행해 차이를 보여 줍니다. `--check-quiet`은 창을 열지 않고 격리를 확인합니다.

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## 포커스 확인

Windows에서는 게임을 마친 뒤 이미 열려 있는 PowerShell에서 `.\taxfree.exe --check 2>&1 | Out-String` 명령을 실행하세요. 테스트 창이 포커스 획득을 12번 시도하는 동안 창을 전환하지 마세요. 예상 결과는 `foreground_changes=0`입니다. macOS와 Linux에서 `taxfree --check` 명령은 실행 환경만 확인하며 포커스 변경을 측정하지 않습니다.

에이전트가 taxfree를 직접 실행해야 합니다. 주 프로세스가 종료되거나 제한 시간이 지나면 Windows에서는 작업 개체에 속한 프로세스를, macOS와 Linux에서는 원래 프로세스 그룹을 정리합니다. 그룹에서 분리된 Unix 프로세스는 계속 실행될 수 있습니다. 기본 제한 시간은 10분입니다.

## 제한 사항

Markdown 규칙은 에이전트에 지침을 제공하며 시스템 전체의 포커스 변경을 차단하지는 않습니다. 실행 중인 브라우저, 다른 서비스, 시스템 대화 상자, 실행기를 거치지 않는 도구는 여전히 작업을 방해할 수 있습니다. 백그라운드 모드와 별도의 브라우저 프로필을 사용하고 입력이나 관리자 권한이 필요한 프로그램은 피하세요.

로컬 MCP 서버는 현재 계정의 권한으로 임의의 프로그램을 실행할 수 있습니다. 신뢰하는 클라이언트만 연결하고 기존 권한 검사를 유지하세요.
