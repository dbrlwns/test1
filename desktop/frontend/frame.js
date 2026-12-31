// 윈도우의 창 단추. 제목 줄을 없애고 탭 줄과 합쳐서(desktop/main.go의 Frameless), 윈도우가 하던 일을 여기서 한다.
// 끌어서 옮기기와 가장자리를 끌어 크기 바꾸기는 Wails가 해 준다. 끌 수 있는 곳은 style.css의 --wails-draggable이 정한다.
import { Window } from "/wails/runtime.js";

const $ = (id) => document.getElementById(id);

export function setup() {
  $("frame").hidden = false;
  $("minimise").addEventListener("click", () => Window.Minimise());
  $("maximise").addEventListener("click", () => Window.ToggleMaximise());
  $("closeWindow").addEventListener("click", () => Window.Close());
  $("bar").addEventListener("dblclick", (event) => { if (!event.target.closest("button")) Window.ToggleMaximise(); });
  // 단추를 누르지 않고도 커지거나 돌아올 수 있다. 화면 맨 위로 끌거나 Win+↑를 눌렀을 때다.
  window.addEventListener("resize", drawMaximise);
  drawMaximise();
}

async function drawMaximise() {
  const maximised = await Window.IsMaximised();
  $("maximise").textContent = maximised ? "\ue923" : "\ue922"; // 윈도우에 든 아이콘 글꼴의 글자다
  $("maximise").title = maximised ? "이전 크기로" : "최대화";
  $("maximise").setAttribute("aria-label", $("maximise").title);
}
