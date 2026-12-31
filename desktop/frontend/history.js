// 기록 찾기 화면. 찾고 지우는 일은 서버가 하고, 여기서는 보여 주기만 한다.
import { send } from "./bridge.js";
import { label, pressed, windows } from "./keys.js";

const $ = (id) => document.getElementById(id);
const views = ["전체", "명령", "대화", "세션"];
const sessions = 3;

let search = 0; // 몇 번째로 찾은 것인지. 서버가 옛 목록에서 고른 것을 무시하게 한다
let rows = [], chosen = 0, view = 0, session = null, record = null, asking = false, problem = "";
let closed = () => {};

export const isOpen = () => !$("history").hidden;

export function setup(onClose) {
  closed = onClose;
  $("views").prepend(...views.map((name, i) => button(name, () => { session = null; show(i); })));
  $("views").addEventListener("mousedown", (event) => event.preventDefault()); // 옆의 Tab 표시를 눌러도 찾는 칸이 키를 계속 받는다
  $("word").addEventListener("input", () => find());
  $("history").addEventListener("mousedown", (event) => { if (event.target === $("history")) close(); });
  $("history").addEventListener("keydown", keydown);
}

export function open() {
  $("history").hidden = false;
  session = null;
  $("word").focus();
  $("word").select();
  show(view);
}

export function close() {
  $("history").hidden = true;
  closed();
}

function show(next) {
  view = next;
  $("views").querySelectorAll("button").forEach((b, i) => b.setAttribute("aria-selected", String(i === view && !session)));
  find();
  $("word").focus();
}

function find() {
  asking = false;
  send("find", { search: ++search, text: session ? "" : $("word").value, view: session ? 0 : view, session: session?.id ?? 0 });
}

// found는 찾은 결과를 받는다. 그사이 더 입력했으면 옛 결과는 버린다.
export function found(result) {
  if (result.search !== search) return;
  rows = result.rows ?? []; // 빈 목록은 null로 온다
  problem = result.error;
  $("size").textContent = result.size && `기록 파일 ${result.size}`;
  chosen = session ? Math.max(rows.findIndex((r) => r.title === session.title && r.time === session.time), 0) : Math.min(chosen, Math.max(rows.length - 1, 0));
  $("rows").replaceChildren(...rows.map(line));
  if (!rows.length) $("rows").append(element("li", "empty", problem || (session || $("word").value ? "찾은 기록이 없어요." : "아직 기록이 없어요. 칸에서 명령을 실행하거나 Claude에게 물어보면 여기에 쌓여요.")));
  choose(chosen);
}

function line(row, i) {
  const item = element("li");
  item.dataset.kind = row.kind;
  item.setAttribute("role", "option");
  const detail = element("small", "", `${row.time} · ${row.folder.split(/[/\\]/).pop() || "/"} · `);
  detail.append(element("span", row.failed ? "failed" : "", row.result));
  item.append(element("b", "", (row.kind === "turn" ? "✻ " : "") + row.title.replaceAll("\n", " ")), detail);
  item.addEventListener("click", () => choose(i));
  item.addEventListener("dblclick", again);
  return item;
}

function choose(i) {
  chosen = Math.min(Math.max(i, 0), Math.max(rows.length - 1, 0));
  record = null;
  asking = false;
  [...$("rows").children].forEach((item, n) => item.setAttribute("aria-selected", String(rows.length > 0 && n === chosen)));
  $("rows").children[chosen]?.scrollIntoView({ block: "nearest" });
  $("record").replaceChildren();
  if (rows.length) send("read", { search, number: chosen });
  actions();
}

// read는 고른 기록의 내용이나, 고른 기록으로 하려던 일의 결과를 받는다.
export function read(result) {
  if (result.search !== search) return;
  if (result.close) return close();
  if (result.problem) return actions(label(result.problem));
  if (result.number !== chosen) return;
  record = result;
  const row = rows[chosen];
  $("record").className = row.kind === "command" ? "output" : "";
  $("record").replaceChildren(...mark(row.kind === "command" ? `$ ${row.title}\n\n${result.text}` : result.text || `이 칸에서 한 일이 ${result.size}개 있어요.`));
  $("record").querySelector("mark")?.scrollIntoView({ block: "center" });
  actions();
}

// mark는 찾는 말에 색을 칠한다. 기록에 HTML이 들어 있어도 글자로만 보이도록, 글자와 요소를 따로 만든다.
function mark(text) {
  const word = $("word").value.toLowerCase(), parts = [];
  const lower = text.toLowerCase();
  if (!word || session || lower.length !== text.length) return [text];
  let from = 0;
  for (let at = lower.indexOf(word); at >= 0 && parts.length < 2000; at = lower.indexOf(word, from)) {
    parts.push(text.slice(from, at), element("mark", "", text.slice(at, at + word.length)));
    from = at + word.length;
  }
  return [...parts, text.slice(from)];
}

function actions(message = "") {
  const row = rows[chosen], bar = $("actions");
  bar.replaceChildren(element("p", "", message));
  if (!row) return;
  if (asking) {
    bar.firstChild.textContent = row.kind === "session" ? `이 세션의 기록 ${record?.size ?? ""}개를 지울까요? 되돌릴 수 없어요.` : "지울까요? 되돌릴 수 없어요.";
    if (row.kind !== "session") bar.append(button("이것만 지우기", () => remove("delete"), "danger"));
    if (row.kind === "session" || record?.size > 1) bar.append(button(row.kind === "session" ? "지우기" : `이 칸 전체 ${record.size}개 지우기`, () => remove("deleteSession"), "danger"));
    bar.append(button("취소", () => { asking = false; actions(); }));
    return;
  }
  if (row.kind === "session") bar.append(button("이 세션 보기 ⏎", again));
  else {
    bar.append(button(row.kind === "turn" ? "대화 잇기 ⏎" : "다시 쓰기 ⏎", again));
    bar.append(button("복사", copy));
    if (row.session && !session) bar.append(button("앞뒤 보기", () => enter(row)));
  }
  if (session) bar.append(button("돌아가기", leave));
  bar.append(button(label("지우기 ⌘⌫"), () => { asking = true; actions(); }));
}

function again() {
  const row = rows[chosen];
  if (!row) return;
  if (row.kind === "session") enter(row);
  else send("again", { search, number: chosen });
}

function enter(row) {
  session = { id: row.session, title: row.title, time: row.time, from: chosen };
  show(view);
}

function leave() {
  chosen = session.from;
  session = null;
  show(view);
}

function copy() {
  if (!record) return;
  const row = rows[chosen];
  // 대화는 질문 뒤에 답변이 이어진다. 답변만 복사한다.
  const text = row.kind === "turn" ? record.text.slice(`❯ ${row.title}\n\n`.length) : record.text;
  send("copy", { text });
  actions("복사했어요.");
}

function remove(what) {
  send(what, { search, number: chosen });
  find();
}

function keydown(event) {
  event.stopPropagation();
  if (event.isComposing || event.keyCode === 229) return;
  const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[event.key];
  if (step) choose(chosen + step);
  else if (event.key === "Escape") {
    if (asking) { asking = false; actions(); } else if (session) leave(); else close();
  } else if (event.key === "Enter" && event.target === $("word")) again();
  else if (event.key === "Tab" && event.target === $("word") && !event.shiftKey) { session = null; show((view + 1) % views.length); }
  else if ((windows ? pressed(event) === "Ctrl+Shift+Backspace" : event.key === "Backspace" && event.metaKey) && rows.length) { asking = true; actions(); }
  else return;
  event.preventDefault();
}

function element(tag, className = "", text = "") {
  const e = document.createElement(tag);
  e.className = className;
  e.textContent = text;
  return e;
}

function button(text, action, className = "") {
  const b = element("button", className, text);
  b.type = "button";
  b.addEventListener("click", action);
  return b;
}
