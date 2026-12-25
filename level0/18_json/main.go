// 18장. 구조체와 JSON 바꾸기.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// config의 필드는 대문자로 시작해야 JSON으로 나간다.
type config struct {
	Title  string   `json:"title"`
	Panes  int      `json:"panes"`
	Colors []string `json:"colors"`
	Note   string   `json:"note,omitempty"` // 비어 있으면 뺀다
	secret string   // 소문자라서 나가지 않는다
}

// loadConfig는 파일에 적힌 값만 기본값 위에 덮어쓴다. 파일이 없으면 기본값을 준다.
func loadConfig(path string) (config, error) {
	c := config{Title: "내 터미널", Panes: 2}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return config{}, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return config{}, fmt.Errorf("%s을 읽지 못했다: %w", filepath.Base(path), err)
	}
	return c, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("== 구조체 → JSON")
	c := config{Title: "작업용", Panes: 3, Colors: []string{"파랑", "초록"}, secret: "비밀"}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	fmt.Println(string(data))

	pretty, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(pretty))

	fmt.Println("== JSON → 구조체")
	var got config
	if err := json.Unmarshal([]byte(`{"title": "집", "panes": 4, "모르는것": 1}`), &got); err != nil {
		return err
	}
	fmt.Printf("%+v\n", got)

	fmt.Println("== 모양을 모르는 JSON")
	var anything map[string]any
	if err := json.Unmarshal([]byte(`{"name": "민수", "age": 20}`), &anything); err != nil {
		return err
	}
	fmt.Printf("%v (%T)\n", anything["age"], anything["age"])

	fmt.Println("== 설정 파일")
	dir, err := os.MkdirTemp("", "go-json-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config.json")

	for _, text := range []string{"", `{"panes": 5}`, `{"panes": "다섯"}`} {
		if text != "" {
			if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
				return err
			}
		}
		loaded, err := loadConfig(path)
		if err != nil {
			fmt.Println("오류:", err)
			continue
		}
		fmt.Println(loaded.Title, loaded.Panes)
	}
	return nil
}
