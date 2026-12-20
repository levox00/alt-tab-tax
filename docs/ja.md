# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · **日本語** · [한국어](ko.md) · [Español](es.md) · [Português (Brasil)](pt-BR.md) · [Français](fr.md)

**あなたは対戦に集中。ビルドはエージェントに。PowerShell はベンチで待機。**

`taxfree` は Windows、macOS、Linux でコマンドをバックグラウンド実行し、出力と終了コードを呼び出し元に返します。1 つの実行ファイルを CLI とローカル MCP サーバーの両方に使えます。

[ダウンロード](https://github.com/levox00/alt-tab-tax/releases/latest) · [エージェントのルール](../AGENTS.md) · [仕組みとテスト（英語）](../README.md)

**バージョン 0.4.0** から、CLI と MCP サーバーは Rust 製です。配布パッケージを使う場合、Rust のインストールは不要です。更新時は検証済みのアーカイブを新しいフォルダーに展開し、既存の MCP 設定で実行ファイルのパスを変更してクライアントを再起動します。`taxfree_status` でパスとバージョンを確認してください。

## インストール

次のプロンプトをエージェントに貼り付け、適用範囲とモードを一度に選択してください。

```text
Alt-Tab Tax を設定してください。次の 2 点を一度に質問し、両方の回答を待ってください。
どの範囲で有効にしますか？
1. グローバル（このクライアントの全プロジェクト）
2. 現在のプロジェクトのみ（プロジェクトのルートから）
3. 指定のディレクトリ（パスと、入れ子の Git リポジトリも含めるかを確認）

どのモードを使いますか？
- 自動（推奨）は Taxfree MCP を使用します。初めから MCP がなく、規則で許可されている場合に限り、
  信頼できる Taxfree ランチャーを使用できます。
- 厳格では Taxfree MCP のみ使用します。利用できなければ停止して報告してください。
どちらのモードでも、許可されたテストの通常のエラーは再確認せずに修正し、同じ隔離環境で再実行します。
起動や隔離に失敗したら停止します。サブエージェントにも同じ規則を適用してください。
選択に合わせて setup.mjs に --mode auto または --mode strict を指定するか、規則を手動で統合します。
より厳しい既存の規則は維持してください。

回答するまでツールの使用、ダウンロード、変更はしないでください。
回答後は次のページの手動インストール手順に従ってください。
https://github.com/levox00/alt-tab-tax#install
OS と CPU に合うパッケージをダウンロードし、展開前にチェックサムを照合してください。
選んだ範囲だけに taxfree MCP サーバーを設定し、フォーカス保護ルールを統合してください。
既存の設定、権限、ルールを保ち、重複を避けてください。範囲を正確に指定できない場合は
変更前に相談してください。変更したパスを報告し、選択範囲で run_quiet を使って
focus-ok をテストしてください。先に再起動が必要なら、テスト手順を教えてください。
```

<details>
<summary><strong>🛠️ 手動インストール · ダウンロード、適用範囲、MCP 設定、テスト</strong></summary>

### 1. 環境に合うパッケージを選ぶ

| OS | ダウンロード | フォーカスを守る仕組み |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | 呼び出しごとに非表示の Win32 デスクトップとジョブオブジェクトを作成 |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | 独立したプロセスセッションで実行。プロファイルで WindowServer と Launch Services へのアクセスを制限し、`open` と `osascript` の実行を禁止 |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | 独立したプロセスセッションと専用のランタイムディレクトリを使用。X11、Wayland、セッション D-Bus のアドレスは継承しない |

macOS と Linux では別の GUI デスクトップを作成しないため、CLI かヘッドレスモードを使ってください。macOS では非推奨の [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7) が必要です。プロファイルを適用できなければ起動を中止します。配布物には発行元の署名がなく、macOS 版は Apple の公証も受けていません。[ソースからビルド](../README.md#build-and-test)することもできます。

同じリリースの [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) をダウンロードします。展開前にファイル名が完全に一致する行を探し、アーカイブのハッシュ値を照合してください。不一致の場合は中止します。

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` 確認後、`C:\Tools\AltTabTax` などの固定の場所に展開します。
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` （Intel の場合は arm64 を x64 に変更）
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` （ARM64 の場合は x64 を arm64 に変更）

macOS と Linux では展開先のディレクトリで次のコマンドを実行します。

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. 適用範囲を選ぶ

複数のプロジェクトで 1 つの実行ファイルを共有できます。[Codex](https://developers.openai.com/codex/mcp/) では次の表から 1 行を選び、同じ行のルールと MCP 設定を使います。

| 適用範囲 | エージェントのルール | MCP 設定 |
| --- | --- | --- |
| ユーザーの全プロジェクト | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| 現在のプロジェクトのみ | `<プロジェクトルート>/AGENTS.md` | `<プロジェクトルート>/.codex/config.toml` |
| 指定のディレクトリ | `<ディレクトリ>/AGENTS.md` | `<ディレクトリ>/.codex/config.toml` |

`CODEX_HOME` が設定済みなら `~/.codex` の代わりに使います。Codex は信頼済みのプロジェクトでのみローカル設定を読み込みます。選んだディレクトリでセッションを開始してください。入れ子の Git リポジトリでは親の設定が読み込まれない場合があります。対象に含めるリポジトリごとに設定してください。範囲を限定する場合は既存のグローバルルールも確認します。

### 3. エージェントを接続する

このリポジトリの [AGENTS.md](../AGENTS.md) にあるルールを、選んだ指示ファイルに追加します。その場所で [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/) が優先される場合はそちらに追加します。既存の指示と承認設定は維持してください。

選んだ設定ファイルに次のセクションを追加します。すでにある場合は更新します。`command` に実行ファイルの絶対パス（例 `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`）を指定します。他の MCP クライアントでは同じ実行ファイルと引数を使い、選択した範囲でローカル stdio サーバーを設定します。

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. 接続をテストする

選んだ場所で新しいセッションを開始し、OS に合う引数で **taxfree → run_quiet** を呼ぶよう依頼します。`exit_code: 0` と標準出力の `focus-ok` を確認します。ツールのログで直接呼び出していることも確認してください。先にターミナルを開くとフォーカスを奪われることがあります。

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

MCP の `run_quiet` は、対応するビルドやテストの定型出力をまとめます。`exit_code` と `truncated` を確認してください。コード、JSON、差分には `output_mode: "raw"` を使います。CLI の出力は変わりません。

機密情報を含まないログは `retain_output: true` を指定すると `read_output` で再確認できます。メモリ内に最大 4 件を最長 10 分間保持し、各ストリームの上限は 4 MiB です。`delta_from` は同じコマンドを再実行して差分を示します。`--check-quiet` はウィンドウを開かずに分離を確認します。

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## フォーカスの確認

Windows ではゲームを終えてから、すでに開いている PowerShell で `.\taxfree.exe --check 2>&1 | Out-String` を実行します。テスト用ウィンドウが 12 回フォーカスの取得を試みる間、ウィンドウを切り替えないでください。期待値は `foreground_changes=0` です。macOS と Linux の `taxfree --check` は起動環境を検証するだけで、フォーカスの変化は測定しません。

エージェントは taxfree を直接起動します。親プロセスが終了するかタイムアウトになると、Windows ではジョブ内のプロセスを、macOS と Linux では元のプロセスグループを終了します。グループから離れた Unix プロセスは残ることがあります。既定の制限時間は 10 分です。

## 制限事項

Markdown のルールはエージェントへの指示であり、システム全体の動作は制御できません。起動済みのブラウザ、サービス、システムダイアログ、ランチャーを経由しないツールは画面に割り込むことがあります。バックグラウンドモードと専用のブラウザプロファイルを使い、入力や管理者権限を求めるプログラムは避けてください。

ローカル MCP サーバーは現在のアカウント権限で任意のプログラムを実行できます。信頼できるクライアントだけを接続し、既存の権限チェックを有効にしておいてください。
