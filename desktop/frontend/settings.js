// 설정 창. 고르면 바로 적용하고 이 컴퓨터에만 저장한다. 저장하고 적용하는 일은 look.js가 한다.
import { send } from "./bridge.js";
import { change, choice } from "./look.js";

const $ = (id) => document.getElementById(id);
// 요소의 id가 look.js의 choice에 있는 이름과 같다. 새로 더할 때는 index.html에 넣고 여기에 이름을 적는다.
const names = ["font", "fontSize", "tabSize", "lineHeight", "theme", "padding", "cursor", "blink"];
let closed = () => {};
let pane = "", title = "", color = ""; // 창에 보이는 탭의 칸, 이름, 색

export function setup(onClose) {
  closed = onClose;
  for (const name of names) $(name).addEventListener("change", ({ target }) => change({ [name]: target.type === "checkbox" ? target.checked : target.value }));
  // 탭의 이름과 색은 서버가 갖고 있다. 이름은 치는 대로 보내야, 창을 띄운 채 다른 탭으로 가도 엉뚱한 탭에 붙지 않는다.
  $("tabName").addEventListener("input", () => { title = $("tabName").value; dress(); });
  for (const button of colors()) button.addEventListener("click", () => { color = button.dataset.color; dress(); });
  $("settings").addEventListener("submit", (event) => { event.preventDefault(); close(); });
  $("settings").addEventListener("mousedown", (event) => { if (event.target === $("settings")) close(); });
}

// show는 지금 고른 값을 창에 적는다. 창을 띄운 채 단축키로 글자 크기를 바꿨을 때도 부른다.
export function show() {
  for (const name of names) $(name)[$(name).type === "checkbox" ? "checked" : "value"] = choice[name];
}

const colors = () => [...$("tabColor").children];

function dress() {
  mark();
  send("dress", { pane, text: title, color });
}

function mark() {
  for (const button of colors()) button.setAttribute("aria-checked", String(button.dataset.color === color));
}

// follow는 지금 탭의 이름과 색을 창에 적는다. 탭이 바뀔 때마다 부른다. 이름을 치는 중이면 그대로 둔다.
export function follow(tab) {
  if (!tab) return;
  const same = tab.panes.some((p) => p.key === pane);
  pane = tab.panes[tab.focus].key;
  $("tabName").placeholder = tab.name;
  if (same && document.activeElement === $("tabName")) return;
  [title, color] = [tab.title, tab.color];
  $("tabName").value = title;
  mark();
}

export function open() {
  show();
  $("settings").hidden = false;
  $("tabName").focus(); // 가장 자주 바꾸는 것이라, 열자마자 이름을 칠 수 있게 한다
  $("tabName").select();
}

export function close() {
  $("settings").hidden = true;
  closed();
}
