# 設定の一覧

[English](../configuration.md)

`remotekeeper` は YAML の設定ファイルを 1 つ読みます。ひな形は `remotekeeper init` で作れます。

| OS | 既定の場所 |
|---|---|
| Linux・macOS | `~/.config/remotekeeper/config.yaml`（`$XDG_CONFIG_HOME/remotekeeper/config.yaml`） |
| Windows | `%AppData%\remotekeeper\config.yaml` |

どのコマンドも `--config <パス>` で別のファイルを使えます。
知らない項目名はエラーになります。書き間違いが黙って無視されることはありません。

## いちばん上の項目

| 項目 | 型 | 既定 | 意味 |
|---|---|---|---|
| `claude_path` | パス | `PATH` から探す | Claude Code の実行ファイル |
| `copilot_path` | パス | `PATH` から探す | GitHub Copilot CLI の実行ファイル |
| `agy_path` | パス | `PATH` から探す | Antigravity CLI の実行ファイル |
| `instances` | 一覧 | なし（必須） | 動かし続ける受け手（下記） |

常駐させたときに CLI が見つからない場合（自分のホームに入れた CLI など）は、`*_path` を書いてください。

## 受け手（instances）

共通の項目：

| 項目 | 型 | 必須 | 意味 |
|---|---|---|---|
| `name` | 文字列 | はい | ほかと重ならない名前。英数字と `.` `_` `-`（64 文字まで）。Claude Code と agy では、アプリの一覧にこの名前が出ます |
| `agent` | `claude` \| `copilot` \| `agy` | はい | どの CLI を動かすか |
| `disabled` | 真偽 | いいえ | 設定は残したまま動かさない |

### `agent: claude`

`dir` の中で `claude remote-control` を動かします。

| 項目 | 型 | 既定 | 渡し方 |
|---|---|---|---|
| `dir` | パス | なし（必須） | 作業フォルダ。絶対パスか `~/` で始める |
| `spawn` | `same-dir` \| `worktree` \| `session` | `same-dir` | `--spawn=` |
| `capacity` | 整数 | Claude の既定 | `--capacity=`（同時に使えるセッション数） |
| `permission_mode` | 文字列 | Claude の既定 | `--permission-mode`（`acceptEdits`・`auto`・`bypassPermissions`・`default`・`dontAsk`・`plan`） |
| `extra_args` | 文字列の一覧 | なし | そのまま後ろに付ける |

決まり：1 つのフォルダで動かせる Claude の受け手は 1 つだけです（Claude Code の仕様）。
同じリポジトリで受け手を増やしたいときは、git worktree で別のフォルダを作ってください。

### `agent: copilot`（macOS・Linux）

`dir` の中で、仮想ターミナルを使って `copilot` を動かします。

| 項目 | 型 | 既定 | 意味 |
|---|---|---|---|
| `dir` | パス | なし（必須） | 作業フォルダ |
| `extra_args` | 文字列の一覧 | なし | `copilot` の後ろに付ける |

決まり：有効にできる Copilot の受け手は 1 つだけです（Incoming connections がパソコン単位の設定のため）。
Windows にはまだ対応していません。

### `agent: agy`

`agy remote-control` の常駐が動いているかを確かめ、止まっていれば起動します。

| 項目 | 型 | 既定 | 意味 |
|---|---|---|---|
| `login_scoped` | 真偽 | `false` | `--session` を付けて起動する（パソコン起動時ではなく、ログイン中だけ動く） |

決まり：有効にできる agy の受け手は 1 つだけです。`dir` や `capacity` など Claude 用の項目は書けません。
remotekeeper は agy の常駐を止めません。止めるときは `agy remote-control stop` を使います。

## 例

```yaml
claude_path: ~/.local/bin/claude

instances:
  - name: workstation
    agent: claude
    dir: ~/projects/app
    capacity: 8
    permission_mode: default

  - name: workstation-review
    agent: claude
    dir: ~/projects/app-review      # 同じリポジトリの git worktree
    spawn: worktree

  - name: workstation-copilot
    agent: copilot
    dir: ~/projects/app

  - name: workstation-agy
    agent: agy
    login_scoped: true

  - name: old-host
    agent: claude
    dir: ~/projects/legacy
    disabled: true
```

## 状態とログの場所

| OS | 場所 |
|---|---|
| Linux・macOS | `~/.local/state/remotekeeper/`（`$XDG_STATE_HOME/remotekeeper/`） |
| Windows | `%LocalAppData%\remotekeeper\` |

- `state.json`：`remotekeeper status` が表示する内容
- `logs/<名前>.log`：受け手ごとの出力（10MB を超えると `.log.1` に回す）
- `supervisor.lock`：`remotekeeper run` が 2 つ同時に動かないようにするためのもの

## 立ち上げ直しの間隔

- 終了したら、5 秒、10 秒、20 秒……と待ち時間を倍にしていきます（最大 5 分）。
- 10 分以上動いていた後の終了なら、待ち時間は 5 秒に戻ります。
- 利用者が対応しないと直らない問題（フォルダを信頼していない・ログインしていない・遠隔操作が方針で無効など）が出たときは、状態を `error` にして 5 分おきに試します。
