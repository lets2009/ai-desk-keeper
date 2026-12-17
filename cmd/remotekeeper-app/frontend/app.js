import { Call } from "/wails/runtime.js";

const call = (method, ...args) => Call.ByName("main.AppService." + method, ...args);
const $ = (id) => document.getElementById(id);
const JA = (navigator.language || "").toLowerCase().startsWith("ja");

const T = {
  add: ["＋ Add folder", "＋ フォルダを追加"],
  emptyTitle: ["No folders yet", "まだフォルダがありません"],
  emptyText: ["Add a project folder and choose an AI. AI Remote Keeper keeps it ready so you can use it from your phone or browser.",
              "プロジェクトのフォルダを追加して、AI を選んでください。スマホやブラウザからいつでも使えるように待ち受けを続けます。"],
  autostart: ["Start at login", "パソコンの起動時に開始"],
  keepAwake: ["Keep the computer awake", "待ち受け中はスリープさせない"],
  keepAwakeTip: ["While a folder is standing by, the computer does not go to sleep by itself (sleep drops every connection). The display can still turn off.",
                 "待ち受け中は、パソコンが勝手にスリープしないようにします（スリープすると接続がすべて切れるため）。画面は消えてもかまいません。"],
  logsFolder: ["Logs folder", "ログのフォルダ"],
  check: ["Check setup", "準備を点検"],
  agent: ["AI", "AI"], folder: ["Folder", "フォルダ"], choose: ["Choose…", "選ぶ…"],
  name: ["Name (shown in the app)", "名前（アプリの一覧に出ます）"], nameRule: ["Letters, digits, . _ - only", "英数字と . _ - だけ"],
  advanced: ["Advanced", "詳細"], capacity: ["Max sessions (0 = default)", "同時に使えるセッション数（0 = 既定）"],
  spawn: ["New sessions", "新しいセッションの作り方"], spawnSame: ["In this folder", "このフォルダで"],
  spawnWorktree: ["In a new git worktree", "git worktree を新しく作って"], spawnSession: ["One session only", "1 セッションだけ"],
  perm: ["Permission mode", "許可モード"], permDefault: ["Claude's default", "Claude の既定"],
  loginScoped: ["Only while logged in", "ログイン中だけ動かす"],
  cancel: ["Cancel", "キャンセル"], saveStart: ["Save and start", "保存して開始"], save: ["Save", "保存"], close: ["Close", "閉じる"],
  addTitle: ["Add a folder", "フォルダを追加"], editTitle: ["Edit", "設定を変える"],
  start: ["Start", "開始"], stop: ["Stop", "停止"], edit: ["Edit", "設定"], remove: ["Remove", "削除"],
  logs: ["Logs", "ログ"], fix: ["Fix in terminal", "ターミナルで直す"], open: ["Open session", "セッションを開く"],
  confirmRemove: ["Remove “%s”? The folder itself is not touched.", "「%s」を削除しますか？フォルダの中身はそのままです。"],
  checkTitle: ["Setup check", "準備の点検"], checking: ["Checking…", "点検中…"],
  logsTitle: ["Logs: %s", "ログ：%s"], noLogs: ["No logs yet.", "まだログがありません。"],
  sessions: ["sessions", "セッション"], restarts: ["restarts", "再起動"], retry: ["retry in %s", "%s 後に再試行"],
  readOnly: ["Another remotekeeper is running (for example the command-line service). This window only shows its status. Stop it to manage hosts here.",
             "別の remotekeeper（コマンド版の常駐など）が動いています。この画面では状態を見るだけです。ここで操作するには、そちらを止めてください。"],
  loadError: ["Could not read the configuration: %s", "設定ファイルを読めませんでした：%s"],
  noteClaude: ["Before the first start, open Claude Code once in this folder (use “Fix in terminal”), sign in and trust the folder.",
               "初めて使う前に、このフォルダで一度 Claude Code を開き（「ターミナルで直す」）、ログインとフォルダの信頼を済ませてください。"],
  noteCopilot: ["macOS/Linux only. Open copilot once in this folder, choose “Yes, and remember”, then in /environments turn on “Accept remote connections” and “Allow creating new sessions”.",
                "macOS・Linux のみ。このフォルダで一度 copilot を開いて「Yes, and remember」を選び、/environments で「Accept remote connections」と「Allow creating new sessions」を On にしてください。"],
  pickCli: ["Choose location…", "場所を指定…"],
  cliMissing: ["%s was not found on this computer. Install it, or choose where its executable is.", "このパソコンで %s が見つかりません。インストールするか、実行ファイルの場所を指定してください。"],
  noteAgy: ["agy runs one background service per computer (no folder). Remote sessions start in your home folder: tell the agent which folder to work in at the start of the conversation.",
            "agy の常駐はパソコンに 1 つで、フォルダの指定はありません。遠隔の会話はホームフォルダで始まるので、会話の最初に「D:\\ai-syain で作業して」のように作業するフォルダを伝えてください。"],
  noteCodex: ["Codex runs one background service per computer (no folder). Pair your phone once from the ChatGPT desktop app (Codex); after that it stays connected. Do not keep the desktop app open at the same time.",
              "Codex の常駐はパソコンに 1 つで、フォルダの指定はありません。スマホとの最初のペアリングだけ ChatGPT デスクトップアプリ（Codex）で行ってください。以後は常駐だけで繋がります。デスクトップアプリは同時に開かないでください。"],
  noteGrok: ["Experimental. Keeps Grok Build's background service connected to grok.com. Sign in once with “Fix in terminal” (grok login). One per computer.",
             "試験的な機能です。Grok Build の常駐を grok.com につないだままにします。初回は「ターミナルで直す」で grok login を済ませてください。パソコンに 1 つだけ。"],
};
const t = (k, ...a) => { let s = (T[k] || [k, k])[JA ? 1 : 0]; a.forEach(v => { s = s.replace("%s", v); }); return s; };

const STATUS = {
  connected: ["Standing by", "待ち受け中", "ok"], running: ["Running", "動作中", "ok"],
  connecting: ["Connecting…", "接続中…", "warn"], starting: ["Starting…", "起動中…", "warn"],
  backoff: ["Restarting soon", "まもなく再起動", "warn"], error: ["Needs attention", "要対応", "bad"],
  stopped: ["Stopped", "停止中", ""], disabled: ["Stopped", "停止中", ""], unknown: ["Unknown", "不明", ""],
};
const AGENTS = { claude: "Claude Code", copilot: "Copilot CLI", agy: "agy", codex: "Codex", grok: "Grok" };

// Hints come from Go in English; show Japanese for the common ones.
const HINTS_JA = [
  [/^signed in \((.+?), login expires (\S+), in (-?\d+) days\)$/, "ログイン済み（$1・期限 $2、あと $3 日）"],
  [/^signed in \((.+?)\)$/, "ログイン済み（$1）"],
  [/^binary (\S+) \((.+)\)$/, "CLI：$1（$2）"],
  [/^(.+?): (.+) \(workspace trusted\)$/, "$1：$2（信頼済み）"],
  [/^(.+?): (.+) \(folder trusted\)$/, "$1：$2（信頼済み）"],
  [/^(.+?): (.+) is not trusted yet: run `claude`.*/, "$1：$2 はまだ信頼されていません。「ターミナルで直す」で Claude Code を開き、信頼してください"],
  [/^(.+?): (.+) is not trusted yet: run `copilot`.*/, "$1：$2 はまだ信頼されていません。「ターミナルで直す」で copilot を開き、「Yes, and remember this folder」を選んでください"],
  [/^(.+?): folder not found: (.+)$/, "$1：フォルダが見つかりません（$2）"],
  [/^(.+?): (.+) \(could not read trust settings.*/, "$1：$2（信頼の設定を読めませんでした。失敗したら一度 claude を開いてください）"],
  [/^(.+?): (.+) \(no remembered folders yet.*/, "$1：$2（まだ信頼済みのフォルダがありません。copilot を開いて「Yes, and remember」を選んでください）"],
  [/^not signed in: run `claude`.*/, "ログインしていません。「ターミナルで直す」で Claude Code を開き、/login してください"],
  [/^note: Remote Control needs a claude\.ai subscription sign-in$/, "注意：Remote Control には claude.ai のサブスクでのログインが必要です"],
  [/^incoming connections are off.*/, "Incoming connections が Off です。copilot の /environments で「Accept remote connections」と「Allow creating new sessions」を On にしてください"],
  [/^incoming connections: Accept remote connections = On$/, "Incoming connections：Accept remote connections は On"],
  [/^token found in the environment.*/, "環境変数にトークンがあります"],
  [/^signed in through GitHub CLI.*/, "GitHub CLI（gh）でログイン済み"],
  [/^sign-in not confirmed.*/, "ログインを確認できませんでした。求められたら copilot login を実行してください"],
  [/^remote-control daemon: running$/, "遠隔操作の常駐：動作中"],
  [/^remote-control daemon: (.+) \(remotekeeper run will start it\)$/, "遠隔操作の常駐：$1（AI Remote Keeper が起動します）"],
  [/^`(\w+)` not found in PATH.*/, "$1 が見つかりません。インストールするか、「場所を指定…」で実行ファイルを選んでください"],
  [/^duplicate instance name "(.+)"$/, "「$1」という名前はもう使われています。別の名前にしてください"],
  [/^(.+) and (.+) use the same dir (.+) \(one Remote Control host per folder\)$/, "$3 はもう「$1」で使っています。1 つのフォルダに待ち受けは 1 つだけです"],
  [/^instance \d+: invalid name .*/, "名前は英数字と . _ - だけで付けてください"],
  [/^only one (agy|copilot|codex|grok) instance is supported.*/, "$1 の待ち受けは 1 台に 1 つだけです"],
  [/run `claude` once in (.+) and accept the workspace trust dialog/, "$1 で一度 Claude Code を開き、フォルダを信頼してください（「ターミナルで直す」）"],
  [/sign in to Claude Code.*/, "Claude Code にログインしていません。「ターミナルで直す」を押し、開いた窓で /login してください"],
  [/another Remote Control host is already registered for this folder/, "このフォルダには別の待ち受けがすでに登録されています"],
  [/run `copilot` once in (.+) and choose "Yes, and remember this folder"/, "$1 で一度 copilot を開き、「Yes, and remember this folder」を選んでください"],
  [/remote control is turned off for this GitHub account or organization.*/, "この GitHub アカウント（または組織）では遠隔操作が無効です。github.com の Copilot の設定を確かめてください"],
  [/turn on "Accept remote connections"/, "copilot の /environments → Incoming connections で「Accept remote connections」を On にしてください"],
  [/sign in: run `copilot login`.*/, "copilot にログインしてください（copilot login）"],
  [/create the folder or fix `dir`.*/, "フォルダが見つかりません。フォルダを作るか、設定でフォルダを選び直してください"],
  [/install the CLI or choose its location in the settings.*/, "CLI が見つかりません。インストールするか、「設定」→「場所を指定…」で実行ファイルを選んでください。見つかれば自動で起動します"],
  [/^the ChatGPT desktop app is open and handles Codex remote control.*/, "ChatGPT デスクトップアプリが開いているので、Codex の遠隔操作はアプリに任せています。アプリを終了すると AI Remote Keeper が引き継ぎます"],
  [/install the CLI or set its path.*/, "CLI が見つかりません。インストールするか、「設定」→「場所を指定…」で実行ファイルを選んでください"],
  [/copilot instances are not supported on Windows yet|use macOS or Linux for copilot.*/, "Windows ではまだ Copilot を使えません"],
  [/^agy did not start its remote-control daemon.*/, "agy の遠隔操作の常駐が動き出しません。アカウントによっては遠隔操作が使えません（Google Workspace は管理者の許可が必要）。ターミナルで agy を開き /remote-control と打つと理由が出ます。重複して起動しないよう、15 分おきに「止めてから起動し直す」で自動で直そうとします（すぐ試すなら「停止」→「開始」）"],
  [/^codex remote-control is not connected.*/, "Codex の遠隔操作につながっていません。最初のペアリングを ChatGPT デスクトップアプリ（Codex）で済ませ、codex login でログインしてください。ログインにはアプリは触れません"],
  [/^grok is not signed in.*/, "Grok にログインしていないため中継が切れています。「ターミナルで直す」で grok login を実行し、「停止」→「開始」を押してください"],
  [/^agy does not report the daemon status here.*/, "agy が常駐の状態を正しく返さないため（Windows など）、動いているかは https://antigravity.google.com の一覧で確かめてください（agy と同じ Google アカウントで開く）"],
  [/^daemon status: not registered$/, "agy の常駐がまだ登録されていません（登録を試しています）"],
  [/^daemon status: not running$/, "agy の常駐が止まっています（起動を試しています）"],
  [/run `agy remote-control start` by hand.*/, "ターミナルで agy remote-control start を実行して、必要な操作を確かめてください"],
];
// Labels of the one-click fix buttons, by action ID.
const ACTION_JA = {
  "choose-cli": "CLI の場所を選ぶ", install: "入れ方を見る",
  trust: "開いてフォルダを信頼する", login: "ログインする", account: "アカウントの画面",
  "copilot-settings": "github.com の Copilot 設定を開く", environments: "Copilot を開く（/environments）",
  "agy-start": "agy で原因を見る", "agy-list": "Antigravity の一覧を開く",
  chatgpt: "ChatGPT を開いてペアリング", help: "仕組みの説明",
};
const actionLabel = (a) => (JA && ACTION_JA[a.id]) || a.label;
const hintText = (h) => { if (!JA || !h) return h; for (const [re, ja] of HINTS_JA) if (re.test(h)) return h.replace(re, ja); return h; };

const esc = (s) => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
let current = { instances: [] };
let editing = null;

function applyI18n() {
  document.documentElement.lang = JA ? "ja" : "en";
  document.querySelectorAll("[data-i18n]").forEach(el => { el.textContent = t(el.dataset.i18n); });
}

async function refresh() {
  try { current = await call("Overview"); } catch (e) { console.error(e); return; }
  render();
}

function render() {
  const ov = current, list = $("list");
  $("version").textContent = "v" + ov.version;
  const banner = ov.loadError ? t("loadError", ov.loadError) : ov.readOnly ? t("readOnly") : "";
  $("banner").textContent = banner; $("banner").classList.toggle("hidden", !banner);
  const items = ov.instances || [];
  $("empty").classList.toggle("hidden", items.length > 0);
  const on = items.filter(i => i.enabled && (i.status === "connected" || i.status === "running")).length;
  const total = items.filter(i => i.enabled).length;
  const anyBad = items.some(i => i.enabled && i.status === "error");
  const anyWait = items.some(i => i.enabled && !["connected", "running", "error"].includes(i.status));
  $("logo").className = "logo " + (!total ? "" : anyBad ? "bad" : anyWait || on < total ? "warn" : "ok");
  $("summary").textContent = items.length ? (JA ? `${total} 台中 ${on} 台が待ち受け中` : `${on} of ${total} standing by`) : "";
  const ro = !!ov.readOnly;
  list.innerHTML = items.map(i => {
    const [en, ja, cls] = STATUS[i.status] || [i.status, i.status, ""];
    const parts = [JA ? ja : en];
    if (i.sessions) parts.push(JA ? `セッション ${i.sessions}` : `${i.sessions} ${t("sessions")}`);
    if (i.restarts) parts.push(JA ? `再起動 ${i.restarts} 回` : `${i.restarts} ${t("restarts")}`);
    if (i.retryIn) parts.push(t("retry", JA ? i.retryIn.replace(/(\d+)h/, "$1時間").replace(/(\d+)m/, "$1分").replace(/(\d+)s/, "$1秒") : i.retryIn));
    const acts = (i.actions || []).map((a, n) =>
      `<button class="small ${n === 0 ? "primary" : ""}" data-act="action" data-id="${esc(a.id)}" data-kind="${esc(a.kind)}" data-name="${esc(i.name)}" ${ro ? "disabled" : ""}>${a.kind === "url" ? "↗ " : ""}${esc(actionLabel(a))}</button>`).join("");
    const problem = (i.status === "error" || i.status === "backoff") && (i.hint || i.lastError)
      ? `<div class="problem"><b>!</b> ${esc(hintText(i.hint) || i.lastError)}${acts ? `<div class="fixes">${acts}</div>` : ""}</div>`
      : (i.status === "running" && i.hint ? `<div class="dir">${esc(hintText(i.hint))}</div>` : "");
    const btn = (k, act, extra = "") => `<button class="small ${extra}" data-act="${act}" data-name="${esc(i.name)}" ${ro ? "disabled" : ""}>${t(k)}</button>`;
    return `<div class="card">
      <div class="top"><span class="dot ${cls}"></span><span class="name">${esc(i.name)}</span>
        <span class="agent">${AGENTS[i.agent] || i.agent}</span><span class="state">${esc(parts.join(" · "))}</span></div>
      ${i.dir ? `<div class="dir">${esc(i.dir)}</div>` : ""}
      ${problem}
      <div class="buttons">
        ${i.enabled ? btn("stop", "stop") : btn("start", "start", "primary")}
        ${i.status === "error" && !(i.actions || []).length ? btn("fix", "fix", "primary") : btn("fix", "fix")}
        ${i.sessionUrl ? `<button class="small" data-act="open" data-url="${esc(i.sessionUrl)}">${t("open")}</button>` : ""}
        <button class="small" data-act="logs" data-name="${esc(i.name)}">${t("logs")}</button>
        ${btn("edit", "edit")}
        ${btn("remove", "remove", "danger")}
      </div></div>`;
  }).join("");
}

$("list").addEventListener("click", async (ev) => {
  const b = ev.target.closest("button[data-act]"); if (!b) return;
  const name = b.dataset.name;
  try {
    switch (b.dataset.act) {
      case "start": await call("Start", name); break;
      case "stop": b.disabled = true; await call("Stop", name); break;
      case "fix": await call("Fix", name); break;
      case "action":
        if (b.dataset.kind === "edit") { openEditor(current.instances.find(i => i.name === name)); return; }
        await call("RunAction", name, b.dataset.id); break;
      case "open": await call("OpenURL", b.dataset.url); break;
      case "logs": showLogs(name); return;
      case "edit": openEditor(current.instances.find(i => i.name === name)); return;
      case "remove": if (confirm(t("confirmRemove", name))) await call("RemoveInstance", name); break;
    }
  } catch (e) { alert(e.message || e); }
  refresh();
});

const CLI_NAMES = { claude: "Claude Code (claude)", copilot: "Copilot CLI (copilot)", agy: "Antigravity CLI (agy)", codex: "Codex CLI (codex)", grok: "Grok Build (grok)" };
let agentsInfo = [];
async function refreshAgents() {
  try { agentsInfo = await call("Agents"); } catch (e) { agentsInfo = []; }
  showCliState();
}
function showCliState() {
  const a = $("agentSel").value, info = agentsInfo.find(x => x.agent === a);
  const missing = info && !info.found;
  $("cliMissing").classList.toggle("hidden", !missing);
  if (missing) $("cliMissingText").textContent = t("cliMissing", CLI_NAMES[a] || a);
}
$("pickCli").addEventListener("click", async () => {
  const a = $("agentSel").value;
  try {
    const p = await call("PickExecutable", a);
    if (!p) return;
    await call("SetAgentPath", a, p);
    await refreshAgents();
  } catch (e) { $("editError").textContent = hintText(e.message || String(e)); }
});

function updateAgentFields() {
  const a = $("agentSel").value;
  showCliState();
  document.querySelectorAll(".for-dir").forEach(el => el.classList.toggle("hidden", a === "agy" || a === "codex" || a === "grok"));
  document.querySelectorAll(".for-claude").forEach(el => el.classList.toggle("hidden", a !== "claude"));
  document.querySelectorAll(".for-agy").forEach(el => el.classList.toggle("hidden", a !== "agy"));
  $("dirInput").required = a === "claude" || a === "copilot";
  $("agentNote").textContent = t({ claude: "noteClaude", copilot: "noteCopilot", agy: "noteAgy", codex: "noteCodex", grok: "noteGrok" }[a]);
}

function suggestName(dir) {
  const base = (dir.split(/[\\/]/).filter(Boolean).pop() || "host").replace(/[^A-Za-z0-9._-]/g, "-").replace(/^[^A-Za-z0-9]+/, "");
  return (base || "host").slice(0, 64);
}

function openEditor(inst) {
  editing = inst || null;
  const f = $("editForm"); f.reset();
  $("editTitle").textContent = inst ? t("editTitle") + "：" + inst.name : t("addTitle");
  f.querySelector("[type=submit]").textContent = t(inst && !inst.enabled ? "save" : "saveStart");
  $("editError").textContent = "";
  if (inst) {
    f.agent.value = inst.agent; f.dir.value = inst.dir || ""; f.hostName.value = inst.name;
    f.capacity.value = inst.capacity || 0; f.spawn.value = inst.spawn || "same-dir";
    f.permissionMode.value = inst.permissionMode || ""; f.loginScoped.checked = !!inst.loginScoped;
  }
  updateAgentFields();
  refreshAgents();
  $("editor").showModal();
}

$("agentSel").addEventListener("change", updateAgentFields);
$("pick").addEventListener("click", async () => {
  try {
    const d = await call("PickFolder");
    if (d) { $("dirInput").value = d; if (!$("nameInput").value) $("nameInput").value = suggestName(d); }
  } catch (e) { /* cancelled */ }
});
$("dirInput").addEventListener("change", () => { if (!$("nameInput").value) $("nameInput").value = suggestName($("dirInput").value); });
$("cancelEdit").addEventListener("click", () => $("editor").close());
$("editForm").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const f = ev.target;
  const inst = {
    name: f.hostName.value.trim(), agent: f.agent.value, dir: !["claude", "copilot"].includes(f.agent.value) ? "" : f.dir.value.trim(),
    spawn: f.spawn.value, capacity: parseInt(f.capacity.value || "0", 10), permissionMode: f.permissionMode.value,
    loginScoped: f.loginScoped.checked, enabled: editing ? editing.enabled : true,
  };
  try {
    await call("SaveInstance", editing ? editing.name : "", inst);
    $("editor").close(); refresh();
  } catch (e) { $("editError").textContent = hintText(e.message || String(e)); }
});

function showPanel(title, html) { $("panelTitle").textContent = title; $("panelBody").innerHTML = html; $("panel").showModal(); }
$("closePanel").addEventListener("click", () => $("panel").close());

async function showLogs(name) {
  const text = await call("Logs", name);
  showPanel(t("logsTitle", name), `<pre class="log">${esc(text || t("noLogs"))}</pre>`);
  const pre = $("panelBody").querySelector("pre"); pre.scrollTop = pre.scrollHeight;
}

$("checkBtn").addEventListener("click", async () => {
  showPanel(t("checkTitle"), `<p>${t("checking")}</p>`);
  const items = await call("Check");
  let html = "<ul class='check'>", sec = "";
  for (const it of items || []) {
    if (it.section !== sec) { html += `<h3>${esc(it.section)}</h3>`; sec = it.section; }
    const mark = { ok: "✓", ng: "✕", note: "–" }[it.level];
    html += `<li><span class="lv ${it.level}">${mark}</span><span>${esc(hintText(it.text))}</span></li>`;
  }
  $("panelBody").innerHTML = html + "</ul>";
});

for (const id of ["add", "add2"]) $(id).addEventListener("click", () => openEditor(null));

$("keepAwake").addEventListener("change", async (ev) => {
  try { await call("SetKeepAwake", ev.target.checked); }
  catch (e) { alert(e.message || e); ev.target.checked = !ev.target.checked; }
});
$("logsBtn").addEventListener("click", async () => {
  try { await call("OpenLogs"); } catch (e) { alert(e.message || e); }
});
$("autostart").addEventListener("change", async (ev) => {
  try { await call("SetAutostart", ev.target.checked); }
  catch (e) { alert(e.message || e); ev.target.checked = !ev.target.checked; }
});

applyI18n();
call("Autostart").then(v => { $("autostart").checked = !!v; }).catch(() => {});
$("keepAwakeRow").title = t("keepAwakeTip");
call("KeepAwake").then(v => { $("keepAwake").checked = !!v; }).catch(() => {});
call("Overview").then(ov => { if (ov.os === "linux") $("keepAwakeRow").classList.add("hidden"); }).catch(() => {});
refresh();
setInterval(refresh, 2000);
