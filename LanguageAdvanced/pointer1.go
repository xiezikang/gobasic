package main

//指针的使用
//编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数
//在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
import "fmt"

func pointerAddTen(nums *int) {
	*nums += 10
}
func pointer1() {
	num := 5
	pointerAddTen(&num)
	fmt.Println("Modified value:", num) // 输出: Modified value: 15
}
