package main

import (
	"fmt"
	"slices"
	"testing"
)

// 가장 단순한 테스트.
func TestSplitTwo(t *testing.T) {
	got := split(80, 2)
	want := []int{40, 39}
	if !slices.Equal(got, want) {
		t.Errorf("split(80, 2) = %v, 기대한 값 %v", got, want)
	}
}

// 표 테스트: 넣을 값과 기대한 값을 표로 적고 한 줄씩 확인한다.
func TestSplit(t *testing.T) {
	tests := []struct {
		name string
		cols int
		n    int
		want []int
	}{
		{"한 칸이면 전부", 80, 1, []int{80}},
		{"남는 열은 앞 칸에", 80, 2, []int{40, 39}},
		{"딱 나누어떨어짐", 81, 2, []int{40, 40}},
		{"세 칸", 80, 3, []int{26, 26, 26}},
		{"가장 좁은 창", 3, 2, []int{1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := split(tt.cols, tt.n); !slices.Equal(got, tt.want) {
				t.Errorf("split(%d, %d) = %v, 기대한 값 %v", tt.cols, tt.n, got, tt.want)
			}
		})
	}
}

// 값 하나하나 대신, 항상 지켜져야 하는 규칙을 확인한다.
func TestSplitFillsWindow(t *testing.T) {
	for cols := 5; cols <= 300; cols++ {
		total := 2 // 구분선 두 개
		for _, width := range split(cols, 3) {
			total += width
		}
		if total != cols {
			t.Fatalf("너비 %d인데 칸과 구분선을 더하면 %d", cols, total)
		}
	}
}

// 예제: 출력이 아래 Output과 다르면 실패한다. 설명서에도 실린다.
func Example_split() {
	fmt.Println(split(10, 3))
	// Output: [3 3 2]
}

func BenchmarkSplit(b *testing.B) {
	for b.Loop() {
		split(200, 4)
	}
}
