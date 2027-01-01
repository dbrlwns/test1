// 설정 창. 고르면 바로 적용하고 이 컴퓨터에만 저장한다. 저장하고 적용하는 일은 look.js가 한다.
import { send } from "./bridge.js";
import { change, choice } from "./look.js";

const $ = (id) => document.getElementById(id);
// 요소의 id가 look.js의 choice에 있는 이름과 같다. 새로 더할 때는 index.html에 넣고 여기에 이름을 적는다.
const names = ["font", "fontSize", "tabSize", "lineHeight", "theme", "padding", "cursor", "blink"];
let closed = () => {};
let families = []; // 이 컴퓨터에 설치된 글꼴의 이름
const measured = new Map(); // 글꼴마다 터미널에 쓸 수 있는지. 수백 개를 재면 0.3초쯤 걸려서 한 번만 잰다
let usable = []; // 그 가운데 터미널에 쓸 수 있는 것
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

// list는 설치된 글꼴의 이름을 받는다. 설정 창을 열 때마다 물어봐서, 앱을 켠 뒤에 설치한 글꼴도 나온다.
export function list(names) {
  families = names;
  for (const name of names) if (!measured.has(name)) measured.set(name, fixed(name) && !/^(Wing|Web)dings/.test(name)); // 그림만 든 글꼴은 뺀다
  usable = names.filter((name) => measured.get(name)).sort((a, b) => a.localeCompare(b));
  show();
}

// fixed는 모든 글자의 너비가 같은 글꼴인지 잰다. 아니면 터미널의 칸이 맞지 않는다. 없는 글꼴이면 너비가 제각각인 serif로 재게 되어 거짓이다.
const ruler = document.createElement("canvas").getContext("2d");
function fixed(family) {
  ruler.font = `20px "${family.replaceAll('"', "")}", serif`;
  return Math.abs(ruler.measureText("iiii").width - ruler.measureText("WWWW").width) < 0.1;
}

function listFonts() {
  const options = [new Option("기본 글꼴", ""), ...usable.map((name) => new Option(name))];
  if (!options.some((option) => option.value === choice.font)) { // 전에 직접 적은 이름이거나 지운 글꼴이다
    const missing = families.length && !families.includes(choice.font) && !fixed(choice.font);
    options.push(new Option(missing ? `${choice.font} (설치되지 않음)` : choice.font, choice.font));
  }
  $("font").replaceChildren(...options);
}

// show는 지금 고른 값을 창에 적는다. 창을 띄운 채 단축키로 글자 크기를 바꿨을 때도 부른다.
export function show() {
  listFonts();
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
  send("fonts"); // 답은 list가 받는다
  $("settings").hidden = false;
  $("tabName").focus(); // 가장 자주 바꾸는 것이라, 열자마자 이름을 칠 수 있게 한다
  $("tabName").select();
}

export function close() {
  $("settings").hidden = true;
  closed();
}
