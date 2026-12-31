// 설정 창. 고르면 바로 적용하고 이 컴퓨터에만 저장한다. 저장하고 적용하는 일은 look.js가 한다.
import { change, choice } from "./look.js";

const $ = (id) => document.getElementById(id);
// 요소의 id가 look.js의 choice에 있는 이름과 같다. 새로 더할 때는 index.html에 넣고 여기에 이름을 적는다.
const names = ["font", "fontSize", "lineHeight", "theme", "padding", "cursor", "blink"];
let closed = () => {};

export function setup(onClose) {
  closed = onClose;
  for (const name of names) $(name).addEventListener("change", ({ target }) => change({ [name]: target.type === "checkbox" ? target.checked : target.value }));
  $("settings").addEventListener("submit", (event) => { event.preventDefault(); close(); });
  $("settings").addEventListener("mousedown", (event) => { if (event.target === $("settings")) close(); });
}

// show는 지금 고른 값을 창에 적는다. 창을 띄운 채 단축키로 글자 크기를 바꿨을 때도 부른다.
export function show() {
  for (const name of names) $(name)[$(name).type === "checkbox" ? "checked" : "value"] = choice[name];
}

// open은 창을 연다. tab은 지금 탭의 이름이다.
export function open(tab) {
  show();
  $("tabName").placeholder = tab;
  $("settings").hidden = false;
  $("font").focus();
}

export function close() {
  $("settings").hidden = true;
  closed();
}
