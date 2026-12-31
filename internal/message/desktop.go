package message

// 이 파일에는 데스크톱 앱과 주고받는 내용이 있다. 앱은 이것을 JSON으로 바꿔 화면(frontend)에 그대로 넘긴다.

// Action은 데스크톱 앱이 서버에 시키는 일이다. 일마다 쓰는 칸이 다르다. 어떤 일이 있는지는 server의 desk.do에 있다.
type Action struct {
	Do      string  `json:"do"`
	Pane    string  `json:"pane"`    // Pane.Key
	Text    string  `json:"text"`    // 입력한 글자나 찾는 말
	Number  int     `json:"number"`  // 탭 번호나, 찾은 목록에서 고른 줄
	Cols    int     `json:"cols"`    // 칸의 크기
	Rows    int     `json:"rows"`    //
	Ratio   float64 `json:"ratio"`   // 첫 칸의 몫
	View    int     `json:"view"`    // 찾을 종류
	Color   string  `json:"color"`   // 탭의 색. 이름은 Text에 적는다
	Session int64   `json:"session"` // 0이 아니면 이 세션에서만 찾는다
	Search  int     `json:"search"`  // 몇 번째로 찾은 목록인지. 화면에 보이는 목록이 옛것이면 엉뚱한 기록을 지울 수 있다
}

// Update는 서버가 데스크톱 앱에 알리는 변화다. 바뀐 것만 채운다.
type Update struct {
	State  *State   `json:"state,omitempty"`
	Output []Output `json:"output,omitempty"` // 다 그린 다음 "ready"로 답해야 다음 출력을 보낸다
	News   []News   `json:"news,omitempty"`
	Found  *Found   `json:"found,omitempty"`
	Record *Record  `json:"record,omitempty"`
}

// State는 탭과 칸의 모습이다.
type State struct {
	Tabs    []Tab  `json:"tabs"`
	Active  int    `json:"active"`
	Notice  string `json:"notice"`  // 사용자에게 알릴 말
	Problem string `json:"problem"` // 기록하지 못하고 있으면 그 이유
}

type Tab struct {
	Name    string      `json:"name"`   // 폴더와 실행 중인 프로그램으로 지은 이름
	Title   string      `json:"title"`  // 사용자가 지은 이름. 없으면 비어 있다
	Color   string      `json:"color"`  // 사용자가 고른 색의 이름. 없으면 비어 있다
	Alert   string      `json:"alert"`  // Claude에게 생긴 일의 표시
	Status  string      `json:"status"` // 그 일을 짧게 쓴 말
	Panes   []PaneState `json:"panes"`
	Focus   int         `json:"focus"`
	Stacked bool        `json:"stacked"`
	Ratio   float64     `json:"ratio"`
	Zoomed  bool        `json:"zoomed"`
}

type PaneState struct {
	Key     string `json:"key"`
	Alert   string `json:"alert"`
	Status  string `json:"status"`
	Private bool   `json:"private"`
	Records bool   `json:"records"` // 이 칸에서 한 일을 기록한다
	Claude  bool   `json:"claude"`  // Claude가 켜져 있다
}

// Output은 칸 하나의 셸이 출력한 것이다.
type Output struct {
	Pane  string `json:"pane"`
	Fresh bool   `json:"fresh"` // 지금까지 그린 것을 지우고 처음부터 그린다
	Data  []byte `json:"data"`  // JSON에서는 base64가 된다
}

// News는 칸의 Claude에게 생긴 일이다. 앱을 보고 있지 않으면 맥의 알림으로 보여 준다.
type News struct {
	Pane    string `json:"pane"`
	Tab     string `json:"tab"`
	Text    string `json:"text"`
	Waiting bool   `json:"waiting"`
}

// Found는 기록을 찾은 결과다.
type Found struct {
	Search int    `json:"search"`
	Rows   []Row  `json:"rows"`
	Size   string `json:"size"` // 기록 파일의 크기
	Error  string `json:"error"`
}

// Row는 찾은 기록이나 세션 하나다.
type Row struct {
	Kind    string `json:"kind"` // command, turn, session
	Title   string `json:"title"`
	Time    string `json:"time"`
	Result  string `json:"result"`
	Failed  bool   `json:"failed"`
	Folder  string `json:"folder"`
	Session int64  `json:"session"`
}

// Record는 고른 기록의 내용이거나, 고른 기록으로 하려던 일의 결과다.
type Record struct {
	Search  int    `json:"search"`
	Number  int    `json:"number"`
	Text    string `json:"text"`
	Size    int    `json:"size"`    // 같은 세션에 든 기록의 수
	Close   bool   `json:"close"`   // 할 일을 마쳤으니 검색 화면을 닫는다
	Problem string `json:"problem"` // 하지 못한 이유
}
