# うまく動かないとき

[English](../troubleshooting.md)

まず次を実行します。

```sh
remotekeeper check          # 準備ができているか
remotekeeper status         # いまの状態
remotekeeper logs <名前>    # 受け手ごとの最近の出力（-n 100 で多めに）
```

## AI Remote Keeper が自分で直すこと

何度か失敗しても、あきらめずに試し続けます。

- **CLI が見つからない**（設定を変えたあとも）：試すたびに PATH とよくあるインストール先を探し直し、見つかればすぐ起動します。
- **Claude の待ち受けが 15 分つながらない**：起動し直します。
- **agy の常駐が動き出さない**：2 回失敗したら 15 分待ち、agy の常駐を止めてから起動し直します（これを繰り返します）。
- **Codex が 3 回続けてつながらない**：`codex remote-control stop` のあと、起動し直します。ChatGPT デスクトップアプリが開いている間は、遠隔操作をアプリに任せます。
- **あなたにしか直せないこと**（ログイン・フォルダの信頼・ペアリング）：デスクトップ通知で 1 回だけ知らせます（macOS と、`notify-send` のある Linux）。裏ではゆっくり試し続けるので、直せば自動で戻ります。

## `remotekeeper check` で NG が出たとき

| 表示 | 直し方 |
|---|---|
| `` `claude` not found in PATH``（copilot・agy も同じ） | CLI を入れるか、設定ファイルに `claude_path`・`copilot_path`・`agy_path` を書く |
| `not signed in: run claude and use /login` | `claude` を開いて `/login` |
| `<フォルダ> is not trusted yet`（Claude） | そのフォルダで一度 `claude` を開き、信頼の確認に「はい」と答える |
| `folder not found` | フォルダを作るか、`dir` を直す |
| `incoming connections are off`（Copilot） | `copilot` → `/environments` → Incoming connections → Accept remote connections を On |
| `<フォルダ> is not trusted yet`（Copilot） | そこで `copilot` を開き、「Yes, and remember this folder」を選ぶ |
| `copilot instances are not supported on Windows yet` | Copilot は macOS・Linux で使うか、`disabled: true` にする |
| `` `agy remote-control status` failed`` | 手で実行してエラーの中身を見る |

行頭が `--` のものは注意書きで、失敗ではありません。

## `remotekeeper status` の見方

| STATUS | 意味 |
|---|---|
| `starting` | 起動した直後で、まだ状態が分からない |
| `connecting` | Claude が接続中、またはつなぎ直し中 |
| `connected` | Claude の受け手が登録済み。アプリから使える |
| `running` | Copilot が動いている／agy の常駐が動いている |
| `backoff` | 終了したので、次の起動まで待っている（「retry in」に残り時間） |
| `error` | 利用者の対応が必要。DETAIL に直し方が出る。5 分おきに試す |
| `stopped` | remotekeeper が止めた |
| `disabled` | 設定で `disabled: true` になっている |
| `unknown` | remotekeeper 本体が動いていない。値は前回動いていたときのもの |

`SESSIONS`（Claude のみ）は「使用中 / 上限」です。`RESTARTS` は、remotekeeper を起動してから予期せず終了した回数です。

## よくある問題

**アプリの一覧に受け手が出ない。** `remotekeeper status` を見ます。`connected` なら、アプリに CLI と同じアカウントでログインしているかを確かめてください。

**「supervisor: NOT running」と出る。** `remotekeeper run` を実行するか、常駐の設定を確かめます（[service.md](service.md)）。

**「another `remotekeeper run` is already running」と出る。** 1 人のユーザー・1 つの状態フォルダにつき、remotekeeper は 1 つしか動かせません。もう一方（常駐など）を先に止めてください。

**同じフォルダを 2 回使っている。** Claude Code は 1 つのフォルダに受け手を 1 つしか持てません。2 つ目は git worktree で別のフォルダを作って使います。

**Copilot で「disabled by remote-control policy」と出る。** そのアカウントか組織で遠隔操作が許可されていません。[agents.md](agents.md#github-copilot-climacoslinux試験的) を見てください。

**ターミナルでは動くのに、常駐だと動かない。** 常駐では `PATH` などの環境が違います。CLI が動くシェルからもう一度 `remotekeeper service install` を実行するか、設定ファイルに `*_path` を書いてください。

**ログインの期限が切れた。** 受け手はログインのエラーで止まり、5 分おきに試し直します。ターミナルでログインし直せば、次の試し直しで動き出します。

## 不具合を報告するとき

Issue に、OS、`remotekeeper version`、AI の CLI のバージョン、`remotekeeper check` と `remotekeeper status` の結果、`remotekeeper logs <名前>` の該当部分を書いてください。
送る前に、パスやホスト名など他人に見せたくないものは消してください。
