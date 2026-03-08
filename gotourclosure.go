package main

import "fmt"

// adder 返回一个闭包函数，每个闭包绑定到自己的sum变量
func adder() func(int) int {
	sum := 0 // 这个变量被闭包引用
	return func(x int) int {
		sum += x // 访问并修改外部变量
		return sum
	}
}

// 演示闭包的独立性
func closureExample() {
	fmt.Println("--- 闭包示例 ---")

	// 创建两个独立的adder闭包
	pos, neg := adder(), adder()

	for i := 0; i < 10; i++ {
		fmt.Printf("pos(%d) = %d, neg(%d) = %d\n",
			i, pos(i*2),
			-i, neg(-i*2))
	}

	// 每个闭包维护自己的sum变量
	fmt.Printf("\n闭包的独立性演示:\n")
	add1 := adder()
	add2 := adder()

	fmt.Printf("add1(1) = %d\n", add1(1))   // 1
	fmt.Printf("add1(2) = %d\n", add1(2))   // 3 (1+2)
	fmt.Printf("add2(10) = %d\n", add2(10)) // 10 (独立于add1)
	fmt.Printf("add2(20) = %d\n", add2(20)) // 30 (10+20)
	fmt.Printf("add1(3) = %d\n", add1(3))   // 6 (3+3)
}

// 更复杂的闭包示例
func fibonacci() func() int {
	a, b := 0, 1
	return func() int {
		a, b = b, a+b
		return a
	}
}

func fibonacciExample() {
	fmt.Println("\n--- 斐波那契数列闭包示例 ---")
	f := fibonacci()
	for i := 0; i < 10; i++ {
		fmt.Printf("F(%d) = %d\n", i, f())
	}
}

//func main() {
//	// 闭包的基本概念演示
//	closureExample()
//
//	// 斐波那契数列闭包演示
//	fibonacciExample()
//
//	Gonillinterface()
//}
