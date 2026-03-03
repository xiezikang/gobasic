package main

//题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
//考察点 ：协程的创建与使用、基本的并发控制。
import (
	"fmt"
	"sync"
	"time"
)

func printOdd(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 10; i += 2 {
		fmt.Print("奇数", i)
		time.Sleep(100 * time.Millisecond) // 模拟一些工作
	}
}
func printEven(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 2; i <= 10; i += 2 {
		fmt.Print("偶数", i)
		time.Sleep(100 * time.Millisecond) // 模拟一些工作
	}
}

func goroutine1() {
	var wg sync.WaitGroup
	wg.Add(2)
	go printOdd(&wg)
	go printEven(&wg)
	wg.Wait()
	fmt.Println("\nAll goroutines finished.")
}

// func main() {
// 	goroutine1()
// }
