package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// list는 할 일 목록이다. 슬라이스에 이름을 붙여 메서드를 달았다.
type list []todo

var errNotFound = errors.New("그런 번호가 없어요")

func load(path string) (list, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil // 처음 쓰는 것이다
	}
	if err != nil {
		return nil, err
	}
	var todos list
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("%s의 내용이 잘못됐어요: %w", path, err)
	}
	return todos, nil
}

// save는 다른 파일에 다 쓴 다음 이름을 바꾼다. 쓰다가 꺼져도 원래 파일은 그대로 남는다.
func (l list) save(path string) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "todo-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // 이름을 바꾼 뒤에는 없는 파일이라 아무 일도 없다
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (l *list) add(text string) todo {
	id := 1
	for _, t := range *l {
		id = max(id, t.ID+1) // 지운 번호가 있어도 겹치지 않는다
	}
	t := todo{ID: id, Text: text}
	*l = append(*l, t)
	return t
}

func (l *list) finish(id int) error {
	i := l.index(id)
	if i < 0 {
		return fmt.Errorf("%d번: %w", id, errNotFound)
	}
	(*l)[i].Done = true
	return nil
}

func (l *list) remove(id int) error {
	i := l.index(id)
	if i < 0 {
		return fmt.Errorf("%d번: %w", id, errNotFound)
	}
	*l = slices.Delete(*l, i, i+1)
	return nil
}

func (l *list) index(id int) int {
	return slices.IndexFunc(*l, func(t todo) bool { return t.ID == id })
}
