package main

//题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
//考察点 ：协程使用、函数作为参数、时间统计。

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	tasks := []func(){
		func() {
			time.Sleep(200 * time.Millisecond)
		},
		func() {
			time.Sleep(100 * time.Millisecond)
		},
		func() {
			time.Sleep(300 * time.Millisecond)
		},
	}
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func(i int, task func()) {
			defer wg.Done()
			start := time.Now()
			task()
			duration := time.Since(start)
			fmt.Printf("任务 %d 执行时间: %v\n", i+1, duration)
		}(i, task)
	}

	wg.Wait()

}
