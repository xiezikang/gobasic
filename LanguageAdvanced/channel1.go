package main

//编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
//考察点 ：通道的基本使用、协程间通信
import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 10; i++ {
			ch <- i
			time.Sleep(100 * time.Millisecond) // 模拟一些工作
		}
		close(ch)
	}()

	go func() {
		for num := range ch {
			fmt.Println("Received:", num)
		}
	}()
	time.Sleep(2 * time.Second) // 等待协程完成
}
