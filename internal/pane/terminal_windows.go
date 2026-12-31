package pane

import (
	"cmp"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 윈도우의 가짜 터미널(ConPTY).

// terminal은 셸과, 셸이 연결된 가짜 터미널이다. 맥에서 같은 일을 하는 것은 terminal_darwin.go에 있다.
type terminal struct {
	keys      *os.File // 여기에 쓰면 셸이 받는다
	output    *os.File // 셸의 출력을 여기에서 읽는다
	shell     *os.Process
	directory string
	exited    chan struct{} // 셸이 끝나면 닫힌다

	mu      sync.Mutex
	console windows.Handle // 닫았으면 0
}

var setConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")

// shellCommand는 칸에서 띄울 셸이다. 새 PowerShell, 윈도우에 든 PowerShell, 명령 프롬프트 순서로 찾는다.
func shellCommand() *exec.Cmd {
	for _, name := range []string{"pwsh.exe", "powershell.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return exec.Command(path)
		}
	}
	return exec.Command(cmp.Or(os.Getenv("ComSpec"), "cmd.exe"))
}

func startTerminal(shell *exec.Cmd, width, height int) (*terminal, error) {
	if shell.Err != nil {
		return nil, shell.Err
	}
	// 통로가 두 개다. keys에 쓴 것을 콘솔이 input으로 읽고, 콘솔이 screen에 쓴 것을 output으로 읽는다.
	var input, keys, output, screen windows.Handle
	if err := windows.CreatePipe(&input, &keys, nil, 0); err != nil {
		return nil, err
	}
	if err := windows.CreatePipe(&output, &screen, nil, 0); err != nil {
		windows.CloseHandle(input)
		windows.CloseHandle(keys)
		return nil, err
	}
	t := &terminal{
		keys: os.NewFile(uintptr(keys), "keys"), output: os.NewFile(uintptr(output), "output"),
		directory: shell.Dir, exited: make(chan struct{}),
	}
	if t.directory == "" {
		t.directory, _ = os.Getwd()
	}
	err := windows.CreatePseudoConsole(coord(width, height), input, screen, 0, &t.console)
	// 콘솔이 제 몫을 따로 갖는다. 여기 것을 닫아야 콘솔이 끝났을 때 읽기도 끝난다.
	windows.CloseHandle(input)
	windows.CloseHandle(screen)
	if err == nil {
		t.shell, err = launch(shell, t.console)
	}
	if err != nil {
		t.Close()
		t.closeConsole()
		return nil, err
	}
	go func() {
		t.shell.Wait()
		close(t.exited)
		t.closeConsole() // 셸이 끝나도 콘솔은 남는다. 닫아야 Read가 끝난다.
	}()
	return t, nil
}

// launch는 셸을 콘솔에 붙여서 띄운다. os/exec로는 콘솔을 정해 줄 수 없어서 윈도우의 함수를 바로 부른다.
func launch(shell *exec.Cmd, console windows.Handle) (*os.Process, error) {
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(shell.Args))
	if err != nil {
		return nil, err
	}
	program, err := windows.UTF16PtrFromString(shell.Path)
	if err != nil {
		return nil, err
	}
	var directory *uint16
	if shell.Dir != "" {
		if directory, err = windows.UTF16PtrFromString(shell.Dir); err != nil {
			return nil, err
		}
	}
	// 환경 변수는 하나마다 0으로 끝나고, 맨 끝에 0이 하나 더 온다.
	env := utf16.Encode([]rune(strings.Join(shell.Environ(), "\x00") + "\x00\x00"))

	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attributes.Delete()
	// 이 자리에는 콘솔을 가리키는 주소가 아니라 콘솔의 값을 그대로 넣어야 한다.
	value := *(*unsafe.Pointer)(unsafe.Pointer(&console))
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, value, unsafe.Sizeof(console)); err != nil {
		return nil, err
	}
	start := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	start.Cb = uint32(unsafe.Sizeof(start))
	// 서버의 출력은 server.log로 간다. 비워 둔다고 적지 않으면 셸의 출력까지 그리로 갈 수 있다.
	start.Flags = windows.STARTF_USESTDHANDLES
	// Ctrl+C를 무시하는 상태는 부모에게서 물려받는다. 앱을 켠 프로그램이 그런 상태였으면 칸의 명령을 멈출 수 없으므로 푼다.
	setConsoleCtrlHandler.Call(0, 0)
	var info windows.ProcessInformation
	err = windows.CreateProcess(program, command, nil, nil, false,
		windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT, &env[0], directory, &start.StartupInfo, &info)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(info.Process) // FindProcess가 끝날 때까지 쥐고 있어야 번호가 다른 프로그램에 넘어가지 않는다
	defer windows.CloseHandle(info.Thread)
	return os.FindProcess(int(info.ProcessId))
}

func (t *terminal) Read(buf []byte) (int, error)   { return t.output.Read(buf) }
func (t *terminal) Write(keys []byte) (int, error) { return t.keys.Write(keys) }

func (t *terminal) Close() error {
	t.keys.Close()
	return t.output.Close()
}

func (t *terminal) resize(width, height int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.console != 0 {
		windows.ResizePseudoConsole(t.console, coord(width, height))
	}
}

// folder는 셸이 시작한 폴더다. 맥과 달리 cd로 옮겨 간 곳은 알 수 없어서, PowerShell이 알려 준 것(recorder.folder)이 있으면 그것을 먼저 쓴다.
func (t *terminal) folder() string { return t.directory }

// hangup은 터미널을 닫는다. 윈도우가 셸과 그 안의 프로그램에 끝내라고 알린다. 1초가 지나도 남아 있으면 강제로 끝낸다.
func (t *terminal) hangup() {
	go t.closeConsole()
	time.AfterFunc(time.Second, func() { t.shell.Kill() })
}

// wait은 셸이 끝날 때까지 기다린다.
func (t *terminal) wait() { <-t.exited }

// closeConsole은 콘솔을 한 번만 닫는다. 남은 출력을 누가 읽을 때까지 멈출 수 있어서 잠금을 푼 뒤에 닫는다.
func (t *terminal) closeConsole() {
	t.mu.Lock()
	console := t.console
	t.console = 0
	t.mu.Unlock()
	if console != 0 {
		windows.ClosePseudoConsole(console)
	}
}

func coord(width, height int) windows.Coord {
	return windows.Coord{X: int16(width), Y: int16(height)}
}
