// 5장. 슬라이스와 맵.
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	fmt.Println("== 슬라이스")
	panes := []string{"왼쪽", "오른쪽"}
	panes = append(panes, "아래") // 결과를 꼭 다시 받는다
	fmt.Println(panes, len(panes), panes[0])

	fmt.Println("== 자르기")
	numbers := []int{0, 1, 2, 3, 4}
	fmt.Println(numbers[1:3], numbers[:2], numbers[3:])

	fmt.Println("== 길이와 용량")
	buffer := make([]int, 0, 4)
	fmt.Println(len(buffer), cap(buffer))
	buffer = append(buffer, 1, 2)
	fmt.Println(len(buffer), cap(buffer))

	fmt.Println("== 자른 조각은 원본과 이어져 있다")
	original := []string{"가", "나", "다"}
	part := original[:2]
	part[0] = "★"
	fmt.Println(original)
	copied := slices.Clone(original) // 따로 쓰려면 복사한다
	copied[0] = "가"
	fmt.Println(original, copied)

	fmt.Println("== 자주 쓰는 함수")
	scores := []int{70, 95, 80}
	slices.Sort(scores)
	fmt.Println(scores, slices.Contains(scores, 95), slices.Index(scores, 80))
	fmt.Println(slices.Delete(scores, 0, 1)) // 0번부터 1번 앞까지 뺀다

	fmt.Println("== 맵")
	ages := map[string]int{"민수": 20, "지영": 25}
	ages["하나"] = 30
	delete(ages, "민수")
	fmt.Println(ages["지영"], len(ages))

	age, ok := ages["민수"] // 없는 키
	fmt.Println(age, ok)

	for _, name := range slices.Sorted(maps.Keys(ages)) { // 순서가 필요하면 키를 정렬한다
		fmt.Println(name, ages[name])
	}

	fmt.Println("== 개수 세기")
	count := map[string]int{}
	for _, command := range []string{"ls", "cd", "ls", "ls"} {
		count[command]++ // 없던 키는 0에서 시작한다
	}
	fmt.Println(count)
}
