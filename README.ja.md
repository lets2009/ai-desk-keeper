# AI Remote Keeper（AI リモートキーパー）

[English](README.md) · [ドキュメント](docs/ja/) · [ダウンロード](https://github.com/lets2009/ai-remote-keeper/releases)

**AI コーディングエージェントを、いつでもスマホから使える状態に。**
AI Remote Keeper（コマンド名 `remotekeeper`）は、AI コーディング CLI の **Remote Control（遠隔操作）の受け手**を
Windows・macOS・Linux の上で起動し、落ちたら立ち上げ直し、状態を見せる常駐ツールです。
操作は各社の公式アプリ（スマホ・ブラウザ・デスクトップアプリ）から行います。
出かけている間も、あなたの机（パソコン）を AI のために守っておくアプリです。

> 旧名は Machiuke AI です（v0.1 まで）。


remotekeeper はプロセスを見張るだけの道具です。

- AI のサービスとは直接通信しません。
- ログイン情報・トークン・通信内容に触れません。
- 各社の CLI は手を加えずにそのまま起動します。ログインは利用者が各 CLI で行います。

Anthropic・GitHub・Google ほか、どの AI 提供元とも関係はありません。

> **状況：初期版（v0.2）。デスクトップアプリは v0.2 からです。**
> Claude Code：Windows 11・macOS・Ubuntu 24.04 で確認済み。
> agy（Antigravity）：Windows 11 で確認済み。ほかは試験的。
> Copilot CLI：試験的。不具合の報告を歓迎します。

## デスクトップアプリ

AI Remote Keeper はふつうのデスクトップアプリです。インストールしてアプリ一覧から開き、
プロジェクトのフォルダを追加して AI を選ぶと、待ち受けを続けます。
窓を閉じても、トレイ（Mac はメニューバー）で待ち受けを続けます。止めるときはトレイのメニューから「終了」します。

| OS | ダウンロードするもの | 補足 |
|---|---|---|
| macOS 13 以降（Apple シリコン・Intel） | `AI-Remote-Keeper-<版>-macos-universal.dmg` | まだ公証していないので、初回は右クリック →「開く」 |
| Windows 10・11 | `AI-Remote-Keeper-<版>-windows-amd64-setup.exe` | インストーラー。管理者の許可は不要（展開するだけの `.zip` もあります） |
| Ubuntu 22.04 以降・Debian 12 以降 | `ai-remote-keeper_<版>_amd64.deb`（arm64 もあり） | `sudo apt install ./ai-remote-keeper_*.deb` |

どのパッケージにも、サーバーやスクリプト向けの `remotekeeper` コマンドが入っています。
詳しくは [docs/ja/app.md](docs/ja/app.md) を見てください。

## 対応している AI

| AI | remotekeeper がすること | 状況 |
|---|---|---|
| Claude Code | フォルダごとに `claude remote-control` を起動し、落ちたら立ち上げ直す | 対応 |
| GitHub Copilot CLI | 仮想ターミナルの中で `copilot` を起動し続ける（Incoming connections を On にしておく） | macOS・Linux で対応（試験的） |
| Antigravity CLI（`agy`） | `agy remote-control` の常駐が止まっていたら起動する | 対応（試験的） |
| OpenAI Codex CLI（`codex`） | `codex remote-control` をつないだままにする（最初のペアリングだけ ChatGPT デスクトップアプリで） | 対応 |
| Grok Build（`grok`） | `grok agent leader` を動かし続ける（`grok login` でログイン） | 試験的 |
| Codex | — | 未対応。スマホからの操作には ChatGPT のデスクトップアプリが必要で、CLI だけで受け手になる方法が公開されていません |

## コマンド版の入れ方

画面のないサーバー向けです。

[Releases](https://github.com/lets2009/ai-remote-keeper/releases) から OS に合った実行ファイルをダウンロードします。
Go が入っていれば次でも入ります。

```sh
go install github.com/lets2009/ai-remote-keeper/cmd/remotekeeper@latest
```

## すぐ試す

```sh
remotekeeper init          # 設定ファイルのひな形を作る
$EDITOR ~/.config/remotekeeper/config.yaml
remotekeeper check         # CLI はあるか・ログイン済みか・フォルダは信頼済みか
remotekeeper run           # 前面で動かす。Ctrl-C で全部止まる
```

ログイン時に自動で起動し、落ちても立ち上げ直すようにするには、常駐の設定を書き出します。

```sh
remotekeeper service install
```

書き出すだけで、有効にはしません。表示されたコマンドで有効にします（止め方・外し方は [docs/ja/service.md](docs/ja/service.md)）。

| OS | 仕組み | 有効にするコマンド |
|---|---|---|
| Linux | systemd（ユーザー単位） | `systemctl --user enable --now remotekeeper.service`（サーバーでは `loginctl enable-linger` も） |
| macOS | LaunchAgent | `launchctl bootstrap gui/$UID ~/Library/LaunchAgents/dev.remotekeeper.plist` |
| Windows | タスクスケジューラ（ログオン時・ウィンドウなし） | `schtasks /Create /TN remotekeeper /XML <ファイル> /F` |

状態とログは次で見られます。

```sh
remotekeeper status
remotekeeper logs <名前>
```

## 設定

```yaml
instances:
  - name: workstation          # アプリの一覧に出る名前
    agent: claude
    dir: ~/projects/app        # 1 フォルダにつき受け手は 1 つ
    spawn: same-dir            # same-dir | worktree | session
    capacity: 8                # 同時に使えるセッション数
    permission_mode: default   # --permission-mode にそのまま渡す

  - name: workstation-copilot
    agent: copilot             # macOS・Linux のみ
    dir: ~/projects/app

  - name: workstation-agy
    agent: agy
    login_scoped: true         # agy remote-control start --session
```

全項目は [docs/ja/configuration.md](docs/ja/configuration.md) にあります。

## 最初に一度だけ、各 CLI でやること

remotekeeper はこれらの設定を読んで知らせるだけで、書き換えはしません。

- **Claude Code**：claude.ai のサブスクでログインする（`claude` → `/login`）。設定したフォルダで一度 `claude` を開き、フォルダを信頼する。
- **Copilot CLI**：`copilot login` でログインする。フォルダで `copilot` を開いて「Yes, and remember this folder」を選ぶ。`/environments` → Incoming connections で「Accept remote connections」と「Allow creating new sessions」を On にする。GitHub のアカウントや組織で遠隔操作が許可されている必要があります。
- **agy**：ログインし、一度手で `agy remote-control start` を実行して、必要な操作がないかを確かめる。

詳しくは [docs/ja/agents.md](docs/ja/agents.md) を見てください。

## ファイルの場所

| | Linux・macOS | Windows |
|---|---|---|
| 設定 | `~/.config/remotekeeper/config.yaml` | `%AppData%\remotekeeper\config.yaml` |
| 状態・ログ | `~/.local/state/remotekeeper/` | `%LocalAppData%\remotekeeper\` |

## うまく動かないとき

まず `remotekeeper check`、`remotekeeper status`、`remotekeeper logs <名前>` の結果を見てください。
よくある原因と直し方は [docs/ja/troubleshooting.md](docs/ja/troubleshooting.md) にまとめています。

## ドキュメント

- [デスクトップアプリ](docs/ja/app.md)
- [設定の一覧](docs/ja/configuration.md)
- [AI ごとの準備](docs/ja/agents.md)
- [常駐させる](docs/ja/service.md)
- [うまく動かないとき](docs/ja/troubleshooting.md)
- 英語のみ：[変更履歴](CHANGELOG.md)・[セキュリティ](SECURITY.md)・[開発に参加する](CONTRIBUTING.md)

## 利用規約について

各社の利用規約を守るのは利用者の責任です。remotekeeper は規約の範囲に収まるように作っています。

- 利用者は、各社の CLI で自分のアカウントにログインします。
- CLI は手を加えずに起動します。
- remotekeeper は、ログイン情報や通信を集めたり、保存したり、中継したりしません。

## ライセンス

Apache License 2.0
