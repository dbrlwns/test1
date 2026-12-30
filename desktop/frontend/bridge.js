// Go 쪽(desktop/bridge.go)과 이야기하는 곳.
import { System } from "/wails/runtime.js";

let order = 0;

// send는 서버에 일을 시킨다. Wails는 보낸 순서를 지켜 주지 않아서 번호를 붙인다. Go 쪽이 번호대로 처리한다.
export function send(what, details = {}) {
  System.invoke(JSON.stringify({ order: order++, action: { do: what, ...details } }));
}

// listen은 Go 쪽이 보내는 소식을 받을 함수들을 정한다. 이름은 bridge.go의 tell에서 쓰는 것과 같다.
export function listen(handlers) {
  window.exgo = { receive: (kind, content) => handlers[kind](content) };
}
