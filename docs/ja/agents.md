# AI ごとの準備

[English](../agents.md)

remotekeeper は各社の CLI を起動するだけです。次の準備は、remotekeeper を動かすのと**同じ OS ユーザー**で、ふつうのターミナルから一度だけ行ってください。
終わったら `remotekeeper check` で確かめます。

## Claude Code

必要なもの：Claude Code が入っていて、claude.ai のサブスクでログインしていること（API キーでのログインでは Remote Control を使えません）。

1. ログイン：`claude` を開いて `/login`。`remotekeeper check` で、ログインの方法と期限が見られます。
2. フォルダを信頼する：設定に書くフォルダごとに一度 `claude` を開き、信頼の確認に「はい」と答えます。信頼済みのフォルダの中にあるフォルダは、信頼済みとして扱われます。
3. 受け手を設定に足す：
   ```yaml
   - name: my-laptop
     agent: claude
     dir: ~/projects/app
   ```
4. `remotekeeper run` を実行し、<https://claude.ai/code> か Claude のスマホアプリで `my-laptop` を選びます。

補足

- 1 つのフォルダに受け手は 1 つだけです。同じ `dir` を 2 つ書くとエラーになります。
- `remotekeeper status` の SESSIONS 欄に「使用中 / 上限」（例：`2/8`）が出ます。
- 受け手が止まると、そこで動いていたセッションも止まります。remotekeeper は受け手を立ち上げ直しますが、前のセッションにはつなぎ直さず、新しいセッションから始まります。

## GitHub Copilot CLI（macOS・Linux、試験的）

必要なもの：Copilot CLI が入っていること、Copilot のプラン、GitHub のアカウントや組織で遠隔操作が許可されていること。
Copilot の遠隔操作は対話のセッションでしか使えないため、remotekeeper は仮想ターミナルの中で `copilot` を動かします。

1. ログイン：`copilot login`（または環境変数 `COPILOT_GITHUB_TOKEN`・`GH_TOKEN`、ログイン済みの `gh` でも可）。
2. フォルダで `copilot` を開き、**「Yes, and remember this folder」**を選びます。この確認が出たままだと、remotekeeper は受け手を止めて知らせます。
3. 同じセッションで `/environments` を開き、**Incoming connections** のタブで次を On にします。
   - **Accept remote connections**
   - **Allow creating new sessions**（スマホから新しいセッションを始められるようにする）
4. 受け手を設定に足す：
   ```yaml
   - name: my-laptop-copilot
     agent: copilot
     dir: ~/projects/app
   ```
5. `remotekeeper run` を実行し、github.com（Agents・Recent agent sessions）か GitHub Mobile から操作します。

Copilot が「GitHub environment hosting is disabled by remote-control policy」と出す場合は、そのアカウントか組織で遠隔操作が許可されていません。
github.com の Copilot の設定を確かめてください（組織の場合は管理者がセッションの保存や遠隔操作を許可する必要があることがあります）。remotekeeper からは変えられません。

## Antigravity CLI（agy、試験的）

agy は自分で遠隔操作の常駐を持っています。remotekeeper は 1 分ごとにそれを確かめ、止まっていれば `agy remote-control start --name <名前>` を実行します。

1. agy を入れてログインします。
2. 一度手で `agy remote-control start` を実行し、必要な操作（ログイン・許可など）がないかを確かめます。remotekeeper に任せるなら、`agy remote-control stop` で止めておきます。
3. 受け手を設定に足す：
   ```yaml
   - name: my-laptop-agy
     agent: agy
     login_scoped: true   # 任意
   ```

試してみて分かったこと（Windows・agy 1.5）：

- 遠隔操作が使えるかはアカウントによります。個人の Google アカウントでは使えましたが、Google Workspace のアカウントでは「Remote control is not enabled for your account」と出ました（管理者の許可が必要）。`agy` を開いて `/remote-control` と打つと、使えない理由が表示されます。
- agy の常駐はパソコンに 1 つで、フォルダの指定はありません。遠隔の会話はホームフォルダで始まり、ワークスペースも決まっていません。会話の最初に「D:\\ai-syain で作業して」のように、作業するフォルダを伝えてください。
- agy と、antigravity.google.com を開くブラウザでは、同じ Google アカウントを使ってください。
- 管理者の権限がないと、agy は常駐を「パソコン起動時」ではなく「ログイン時」に動く形で登録します。Windows では `agy remote-control status` が常駐の状態を返さないことがあります。その場合、AI Remote Keeper は「動作中」と表示するので、antigravity.google.com の一覧で確かめてください。

## まだ対応していない AI

| AI | 理由 |
|---|---|
| Codex | スマホからの操作には、macOS・Windows の ChatGPT デスクトップアプリが必要です。CLI だけで受け手になる方法は公開されていません |
| Gemini CLI | 公式の遠隔操作がありません |

## 利用規約について

利用者は、各社の CLI で自分のアカウントにログインします。CLI は手を加えずに動かします。
remotekeeper は、ログイン情報や通信を読んだり、保存したり、中継したりしません。各社の利用規約を守るのは利用者の責任です。
