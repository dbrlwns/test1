// 19장. 시각, 간격, 타이머.
package main

import (
	"fmt"
	"time"
)

func main() {
	seoul := time.FixedZone("KST", 9*60*60)
	start := time.Date(2026, time.December, 24, 21, 5, 0, 0, seoul)

	fmt.Println("== 원하는 모양으로")
	fmt.Println(start.Format("2006-01-02 15:04:05"))
	fmt.Println(start.Format("01/02 15:04"))
	fmt.Println(start.Format(time.RFC3339))
	fmt.Println(start.Year(), int(start.Month()), start.Day(), start.Weekday())

	fmt.Println("== 글자를 시각으로")
	parsed, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-31 09:30", seoul)
	fmt.Println(parsed.Format("1월 2일 15시 4분"), err)
	_, err = time.Parse("2006-01-02", "2026/12/31")
	fmt.Println("모양이 다르면 오류:", err != nil)

	fmt.Println("== 간격")
	wait := 90 * time.Minute
	fmt.Println(wait, wait.Hours(), "시간")
	fmt.Println(start.Add(wait).Format("15:04"))
	fmt.Println("남은 시간:", parsed.Sub(start))
	fmt.Println(start.Before(parsed), start.AddDate(0, 0, 7).Format("01/02"))

	fmt.Println("== 유닉스 시각")
	fmt.Println(start.Unix())
	fmt.Println(time.Unix(1798113900, 0).In(seoul).Format("2006-01-02 15:04"))

	fmt.Println("== 걸린 시간 재기")
	begin := time.Now()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("20ms 넘게 걸렸나?", time.Since(begin) >= 20*time.Millisecond)

	fmt.Println("== 되풀이하기")
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for i := range 3 {
		<-ticker.C
		fmt.Println("똑딱", i+1)
	}

	fmt.Println("== 잠잠해지면 하기")
	quiet := time.NewTimer(30 * time.Millisecond)
	for range 3 {
		time.Sleep(10 * time.Millisecond)
		quiet.Reset(30 * time.Millisecond) // 할 일이 생길 때마다 다시 센다
	}
	<-quiet.C
	fmt.Println("조용해졌다")
}
