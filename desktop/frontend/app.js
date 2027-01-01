// 창의 시작점. 서버가 알려 준 탭과 칸의 모습(state)대로 화면을 맞춘다. 탭과 칸을 만들고 없애는 일은 서버가 한다.
import { listen, send } from "./bridge.js";
import * as frame from "./frame.js";
import * as history from "./history.js";
import { commandOf, label, windows } from "./keys.js";
import { change, choice, onChange } from "./look.js";
import * as settings from "./settings.js";
import { Pane } from "./terminal.js";

const $ = (id) => document.getElementById(id);
const panes = new Map(); // 칸의 열쇠 → Pane
let state = { tabs: [], active: 0 };
const active = () => state.tabs[state.active];
const focused = () => active() && panes.get(active().panes[active().focus].key);
// dialog는 터미널을 가리고 떠 있는 창이다. 여러 개면 맨 앞의 것이다(index.html에서 뒤에 적힌 것).
const dialog = () => [...document.querySelectorAll("section[role]:not([hidden])")].at(-1);

listen({
  update({ state: next, output, found, record }) {
    if (next) render(next);
    if (output) Promise.all(output.map((o) => panes.get(o.pane)?.draw(o))).then(() => send("ready"));
    if (found) history.found(found);
    if (record) history.read(record);
  },
  command: run,
  fonts: settings.list,
  drop({ pane: key, paths }) {
    const pane = panes.get(key);
    if (!pane) return;
    if (focused() !== pane) send("focus", { pane: key });
    const skipped = pane.drop(paths);
    if (!skipped) return;
    $("notice").textContent = `이름에 줄바꿈 같은 글자가 든 파일 ${skipped}개는 넣지 않았어요.`;
    $("notice").hidden = false;
  },
  show(pane) { send("focus", { pane }); },
  goodbye(reason) {
    $("reason").textContent = reason;
    $("goodbye").hidden = false;
    $("again").focus();
  },
});

// run은 메뉴나 단축키로 고른 일을 한다.
function run(name) {
  // 안내를 보다가 단축키를 누르면, 안내를 닫아 한 일이 바로 보이게 한다. 글자 크기는 안내도 함께 바뀌므로 그대로 둔다.
  if (!["guide", "close", "bigger", "smaller", "normal"].includes(name)) closeGuide();
  commands[name] ? commands[name]() : send(name);
}

// commands는 메뉴(desktop/main.go의 menu)에서 고른 일 중에 서버에 바로 넘기지 않는 것이다.
const commands = {
  history: () => (history.isOpen() ? history.close() : history.open()),
  settings: () => settings.open(),
  guide: () => ($("guide").hidden ? openGuide() : closeGuide()),
  bigger: () => change({ fontSize: choice.fontSize + 1 }),
  smaller: () => change({ fontSize: choice.fontSize - 1 }),
  normal: () => change({ fontSize: 13 }),
  nextPane: () => step(+1),
  previousPane: () => step(-1),
  // 떠 있는 창을 닫으려다 칸을 닫지 않게 한다. 연결이 끝났다는 창은 닫을 것이 없다.
  close: () => (dialog() ? { history: history.close, settings: settings.close, guide: closeGuide }[dialog().id]?.() : send("close")),
};
for (let i = 1; i <= 9; i++) commands[`tab${i}`] = () => send("tab", { number: i });

function step(by) {
  const tab = active();
  if (tab?.panes.length > 1) send("focus", { pane: tab.panes[(tab.focus + by + tab.panes.length) % tab.panes.length].key });
}

// ---- 탭과 칸 ----

function render(next) {
  state = next;
  $("tabs").replaceChildren(...state.tabs.map(tabButton));
  fitTabs();
  settings.follow(active());
  const before = document.activeElement;

  const alive = new Set(state.tabs.flatMap((tab) => tab.panes.map((p) => p.key)));
  for (const [key, pane] of panes) if (!alive.has(key)) { pane.close(); panes.delete(key); }

  const used = new Set();
  state.tabs.forEach((tab, i) => {
    // 첫 칸이 닫히면 남은 칸이 첫 칸이 된다. 그 칸이 있던 요소를 이어서 쓴다.
    const old = tab.panes.map((p) => panes.get(p.key)?.element.parentElement).find(Boolean);
    const box = old ?? $("stage").appendChild(Object.assign(document.createElement("div"), { className: "panes" }));
    used.add(box);
    arrange(box, tab, i === state.active);
  });
  for (const box of [...$("stage").children]) if (!used.has(box)) box.remove();

  $("notice").textContent = label(state.notice) || (state.problem && `기록을 저장하지 못하고 있어요. 이유: ${state.problem}`);
  $("notice").hidden = !$("notice").textContent;
  if (!dialog() && !(before instanceof HTMLInputElement)) focused()?.terminal.focus();
}

function arrange(box, tab, visible) {
  box.classList.toggle("active", visible);
  box.classList.toggle("stacked", tab.stacked);
  box.classList.toggle("zoomed", tab.zoomed);
  const created = [];
  tab.panes.forEach((p, i) => {
    let pane = panes.get(p.key);
    if (!pane) {
      pane = new Pane(p.key);
      panes.set(p.key, pane);
      pane.element.addEventListener("mousedown", () => { if (focused() !== pane) send("focus", { pane: p.key }); }, true);
      created.push(pane);
      box.append(pane.element);
    }
    pane.element.classList.toggle("focused", i === tab.focus);
    pane.claude = p.claude;
    pane.wait(p.alert === "!");
    pane.element.style.flexGrow = tab.panes.length < 2 ? 1 : i === 0 ? tab.ratio : 1 - tab.ratio;
    pane.badges.replaceChildren(...badges(tab, p, i).map((text) => Object.assign(document.createElement("span"), { textContent: text })));
  });
  // 끄는 도중에 다른 소식이 와도 이어지도록, 구분선은 있던 것을 계속 쓴다.
  box.tab = tab;
  const line = box.querySelector(".divider"), first = panes.get(tab.panes[0].key).element;
  if (tab.panes.length < 2) line?.remove();
  else if (!line || line.previousElementSibling !== first) first.after(line ?? divider(box));
  for (const pane of created) pane.open(); // 자리를 다 잡은 다음에 열어야 크기를 바르게 잰다
  tab.panes.forEach((p, i) => panes.get(p.key).show(visible && (!tab.zoomed || i === tab.focus)));
}

function badges(tab, pane, i) {
  const other = tab.panes[1 - i];
  return [
    pane.private && "시크릿",
    !pane.records && "이 셸은 기록 안 함",
    tab.zoomed && `크게 보는 중 ${label("⇧⌘⏎")}${other?.alert ? ` · 옆 칸 ${other.status}` : ""}`,
    !tab.zoomed && tab.panes.length > 1 && pane.status,
  ].filter(Boolean);
}

function tabButton(tab, i) {
  const button = document.createElement("button");
  button.className = "tab";
  button.dataset.alert = tab.alert;
  button.setAttribute("aria-selected", String(i === state.active));
  button.dataset.color = tab.color;
  button.title = `${tab.title && `${tab.title} · `}${tab.name} ${label(`⌘${i + 1}`)}${tab.status && ` · Claude: ${tab.status}`}`;
  button.append(Object.assign(document.createElement("span"), { textContent: tab.title || tab.name }));
  if (tab.status) button.append(Object.assign(document.createElement("span"), { className: "status", textContent: tab.status }));
  onPress(button, () => send("tab", { number: i + 1 }));
  return button;
}

// fitTabs는 탭이 들어갈 자리가 모자라면 덜 중요한 것부터 접는다. Claude의 상태를 점으로만 보여 주고(narrow),
// 그래도 모자라면 탭의 여백을 줄이고 오른쪽의 기록 찾기와 단축키를 숨긴다(tight).
function fitTabs() {
  const bar = $("bar");
  const cramped = (room) => [...$("tabs").children].some((tab) => {
    const name = tab.firstChild;
    return tab.scrollWidth > tab.clientWidth || name.clientWidth < Math.min(name.scrollWidth, room);
  });
  bar.classList.remove("narrow", "tight");
  if (cramped(48)) bar.classList.add("narrow");
  if (cramped(14)) bar.classList.add("tight");
}

// onPress는 마우스를 누르는 순간 일을 한다. 아주 빨리 눌렀다 떼면 WebKit이 두 신호의 순서를 바꿔 보내서 click이 오지 않는다.
// 키보드로 누르면 click만 온다.
function onPress(button, action) {
  button.addEventListener("mousedown", (event) => event.button === 0 && action());
  button.addEventListener("click", (event) => event.detail === 0 && action());
}

// divider는 두 칸 사이의 구분선이다. 끄는 동안에는 화면만 바꾸고, 손을 떼면 서버에 비율을 알린다.
function divider(box) {
  const line = document.createElement("div");
  line.className = "divider";
  line.addEventListener("pointerdown", (event) => {
    event.preventDefault();
    line.setPointerCapture(event.pointerId);
    let ratio = box.tab.ratio;
    line.onpointermove = (e) => {
      const { tab } = box;
      const area = box.getBoundingClientRect();
      const at = tab.stacked ? (e.clientY - area.top) / area.height : (e.clientX - area.left) / area.width;
      ratio = Math.min(Math.max(at, 0.12), 0.88);
      tab.panes.forEach((p, i) => { panes.get(p.key).element.style.flexGrow = i === 0 ? ratio : 1 - ratio; });
    };
    line.onpointerup = () => { line.onpointermove = null; send("ratio", { ratio }); };
  });
  line.addEventListener("dblclick", () => send("ratio", { ratio: 0.5 }));
  return line;
}

// ---- 설정 ----

settings.setup(() => focused()?.terminal.focus());
onChange(() => {
  settings.show(); // 이 창을 띄운 채 ⌘+를 눌렀거나, 고를 수 없는 크기를 적었을 때
  for (const pane of panes.values()) pane.restyle();
  fitTabs(); // 탭의 글자 크기가 바뀌었을 수 있다
});

// followScreen은 창을 배율이 다른 모니터로 옮겼을 때 글자의 너비를 다시 맞춘다. 그러지 않으면 오른쪽 끝이 잘린다.
function followScreen() {
  matchMedia(`(resolution: ${devicePixelRatio}dppx)`).addEventListener("change", () => {
    followScreen();
    setTimeout(() => { for (const pane of panes.values()) pane.restyle(); }); // xterm.js도 같은 신호를 받는다. 그 뒤에 잰다
  }, { once: true });
}
followScreen();

// ---- 단축키 안내 ----

function openGuide() {
  $("guide").hidden = false;
  $("guide").querySelector(".card").focus(); // 창이 낮으면 화살표로 넘길 수 있다
}

function closeGuide() {
  if ($("guide").hidden) return;
  $("guide").hidden = true;
  if (dialog()) dialog().querySelector("input, button").focus(); // 기록을 찾다가 열었으면 그리로 돌아간다
  else focused()?.terminal.focus();
}

onPress($("help"), openGuide);
$("closeGuide").addEventListener("click", closeGuide);
$("guide").addEventListener("mousedown", (event) => { if (event.target === $("guide")) closeGuide(); });
for (const [id, close] of [["settings", settings.close], ["guide", closeGuide]]) {
  $(id).addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    event.preventDefault(); // 닫으면 터미널이 입력을 받는다. 막지 않으면 이 Esc가 셸로도 들어가 다음 글자를 삼킨다.
    close();
  });
}

// ---- 시작 ----

if (windows) {
  document.documentElement.dataset.system = "windows";
  frame.setup();
  for (const key of document.querySelectorAll("kbd")) key.textContent = label(key.textContent);
  for (const item of document.querySelectorAll("[title]")) item.title = label(item.title);
  // 터미널보다 먼저 받아야 해서, 맨 바깥에서 내려가는 길(capture)에 듣는다.
  window.addEventListener("keydown", (event) => {
    const command = commandOf(event);
    if (!command) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    if (!event.repeat || ["bigger", "smaller"].includes(command)) run(command);
  }, true);
}

new ResizeObserver(fitTabs).observe($("bar"));
onPress($("add"), () => send("newTab"));
onPress($("find"), history.open);
// 탭 줄이나 칸의 가장자리를 눌러도 터미널이 입력을 계속 받게 한다.
document.addEventListener("mousedown", (event) => {
  if (!event.target.closest(".xterm, section[role]")) event.preventDefault();
});
$("notice").addEventListener("click", () => { $("notice").hidden = true; });
$("again").addEventListener("click", () => {
  $("goodbye").hidden = true;
  for (const pane of panes.values()) pane.close();
  panes.clear();
  $("stage").replaceChildren();
  send("connect"); // 처음부터 다시 그린다
});
history.setup(() => focused()?.terminal.focus());
send("connect");
