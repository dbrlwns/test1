// 9장. 오류 처리.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// errEmpty는 비교할 수 있게 이름을 붙여 둔 오류다.
var errEmpty = errors.New("값이 비어 있다")

// rangeError는 자세한 내용을 함께 담는 오류다. Error 메서드가 있으면 오류로 쓸 수 있다.
type rangeError struct{ port int }

func (e *rangeError) Error() string {
	return fmt.Sprintf("포트 %d는 1~65535가 아니다", e.port)
}

func readPort(text string) (int, error) {
	if text == "" {
		return 0, errEmpty
	}
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("숫자가 아니다: %w", err) // 원래 오류를 감싼다
	}
	if port < 1 || port > 65535 {
		return 0, &rangeError{port}
	}
	return port, nil
}

func loadConfig(text string) (int, error) {
	port, err := readPort(text)
	if err != nil {
		return 0, fmt.Errorf("설정을 읽지 못했다: %w", err)
	}
	return port, nil
}

// safely는 안에서 난 panic을 오류로 바꾼다.
func safely(work func()) (err error) {
	defer func() {
		if reason := recover(); reason != nil {
			err = fmt.Errorf("멈출 뻔했다: %v", reason)
		}
	}()
	work()
	return nil
}

func main() {
	fmt.Println("== 오류 확인하기")
	for _, text := range []string{"8080", "", "팔공", "99999"} {
		port, err := loadConfig(text)
		if err != nil {
			fmt.Println("오류:", err)
			continue
		}
		fmt.Println("포트:", port)
	}

	fmt.Println("== 어떤 오류인지 알아내기")
	_, err := loadConfig("")
	fmt.Println(err == errEmpty, errors.Is(err, errEmpty)) // 감싸져 있어도 Is는 찾는다

	_, err = loadConfig("99999")
	var tooBig *rangeError
	if errors.As(err, &tooBig) {
		fmt.Println("범위를 벗어난 포트:", tooBig.port)
	}

	_, err = os.ReadFile("없는파일.txt")
	fmt.Println(errors.Is(err, os.ErrNotExist))

	fmt.Println("== panic과 recover")
	err = safely(func() {
		numbers := []int{1, 2, 3}
		i := 5
		fmt.Println(numbers[i])
	})
	fmt.Println(err)
	fmt.Println("프로그램은 계속된다")
}
