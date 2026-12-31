// 기록 찾기 화면. 찾고 지우는 일은 서버가 하고, 여기서는 보여 주기만 한다.
import { send } from "./bridge.js";
import { label, pressed, windows } from "./keys.js";

const $ = (id) => document.getElementById(id);
const views = ["전체", "명령", "대화", "세션"];
const sessions = 3;

let search = 0; // 몇 번째로 찾은 것인지. 서버가 옛 목록에서 고른 것을 무시하게 한다
let rows = [], chosen = 0, view = 0, session = null, record = null, asking = false, problem = "";
let searched = "", waiting = false; // 마지막으로 찾은 말과, 그 결과를 기다리는 중인지
let entered = false; // Enter를 누르고 있다. 한 번 누를 때 한 가지 일만 한다
let closed = () => {};

export const isOpen = () => !$("history").hidden;

export function setup(onClose) {
  closed = onClose;
  if (windows) $("word").placeholder = $("word").placeholder.replace("출력, ", ""); // 윈도우에서는 명령의 출력을 저장하지 않는다
  $("views").prepend(...views.map((name, i) => button(name, () => { session = null; show(i); })));
  $("views").addEventListener("mousedown", (event) => event.preventDefault()); // 옆의 Tab 표시를 눌러도 찾는 칸이 키를 계속 받는다
  // 기록이 많으면 찾는 데 시간이 걸려서, 글자를 칠 때마다 찾지 않고 Enter를 누르면 찾는다.
  $("word").addEventListener("input", () => { asking = false; actions(); });
  $("word").addEventListener("compositionend", () => { if (entered) seek(); }); // 한글을 조합하던 중에 Enter를 눌렀다
  $("history").addEventListener("keyup", (event) => { if (event.code === "Enter" || event.code === "NumpadEnter") entered = false; });
  $("history").addEventListener("mousedown", (event) => { if (event.target === $("history")) close(); });
  $("history").addEventListener("keydown", keydown);
}

export function open() {
  $("history").hidden = false;
  session = null;
  entered = false; // 이어 하기로 닫혔으면 Enter를 떼는 신호가 터미널로 갔다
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

// changed는 찾는 말을 고치고 아직 찾지 않았는지 알려 준다.
const changed = () => !session && $("word").value !== searched;

// seek은 찾는 말을 고쳤으면 새로 찾는다. 고치지 않았으면 아무 일도 하지 않고 false를 돌려준다.
function seek() {
  if (!changed()) return false;
  chosen = 0;
  find();
  return true;
}

function find() {
  asking = false;
  if (!session) searched = $("word").value;
  waiting = true;
  send("find", { search: ++search, text: session ? "" : searched, view: session ? 0 : view, session: session?.id ?? 0 });
}

// found는 찾은 결과를 받는다. 그사이 더 입력했으면 옛 결과는 버린다.
export function found(result) {
  if (result.search !== search) return;
  waiting = false;
  rows = result.rows ?? []; // 빈 목록은 null로 온다
  problem = result.error;
  $("size").textContent = result.size && `기록 파일 ${result.size}`;
  chosen = session ? Math.max(rows.findIndex((r) => r.title === session.title && r.time === session.time), 0) : Math.min(chosen, Math.max(rows.length - 1, 0));
  $("rows").replaceChildren(...rows.map(line));
  if (!rows.length) $("rows").append(element("li", "empty", problem || (session || searched ? "찾은 기록이 없어요." : "아직 기록이 없어요. 칸에서 명령을 실행하거나 Claude에게 물어보면 여기에 쌓여요.")));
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
  const word = searched.toLowerCase(), parts = [];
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
  bar.replaceChildren(element("p", "", message || (changed() ? "Enter를 누르면 찾아요." : "")));
  if (changed() && !asking) return; // 지금 Enter는 이어 하기가 아니라 찾기다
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
    if (row.session && !session) bar.append(button("이 칸에서 한 일", () => enter(row)));
  }
  if (session) bar.append(button("돌아가기", leave));
  bar.append(button(label("지우기 ⌘⌫"), () => { asking = true; actions(); }));
}

function again() {
  const row = rows[chosen];
  if (!row || waiting) return; // 결과가 오기 전이면 옛 목록에서 고른 것이다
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
  const text = row.kind === "turn" ? record.text.slice(`❯ ${row.title}\n\n`.length) : windows ? row.title : record.text;
  send("copy", { text });
  actions("복사했어요.");
}

function remove(what) {
  send(what, { search, number: chosen });
  find();
}

function keydown(event) {
  event.stopPropagation();
  const isEnter = event.code === "Enter" || event.code === "NumpadEnter", first = isEnter && !entered;
  if (isEnter) entered = true;
  // 한글을 조합하던 중의 Enter는 조합이 끝난 다음에 처리한다. 맥의 WebKit은 조합을 끝낸 다음에 이 신호(229)를 보낸다.
  if (event.isComposing || (event.keyCode === 229 && !isEnter)) return;
  const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[event.key];
  if (step) choose(chosen + step);
  else if (event.key === "Escape") {
    if (asking) { asking = false; actions(); } else if (session) leave(); else close();
  } else if (isEnter && event.target === $("word")) {
    if (first && !seek()) again();
  } else if (event.key === "Tab" && event.target === $("word") && !event.shiftKey) { session = null; show((view + 1) % views.length); }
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
