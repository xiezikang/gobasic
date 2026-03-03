package main

import "fmt"

// 1. 函数作为变量
func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

// 2. 函数作为参数
func compute(a, b int, operation func(int, int) int) int {
	fmt.Printf("执行计算: %d 和 %d\n", a, b)
	return operation(a, b)
}

// 3. 函数作为返回值
func getOperation(opType string) func(int, int) int {
	switch opType {
	case "add":
		return add
	case "subtract":
		return subtract
	default:
		return func(a, b int) int { return a * b }
	}
}

// 4. 闭包 - 函数可以访问外部变量
func makeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

// 5. 函数集合 - 将函数存储在map中
var operations = map[string]func(int, int) int{
	"add":      add,
	"subtract": subtract,
	"multiply": func(a, b int) int { return a * b },
	"divide":   func(a, b int) int { return a / b },
}

func main() {
	fmt.Println("--- 函数作为值的示例 ---")

	// 1. 函数作为变量
	fmt.Println("\n1. 函数作为变量:")
	var op func(int, int) int = add
	fmt.Printf("3 + 4 = %d\n", op(3, 4))

	op = subtract
	fmt.Printf("10 - 4 = %d\n", op(10, 4))

	// 2. 函数作为参数
	fmt.Println("\n2. 函数作为参数:")
	result := compute(5, 3, add)
	fmt.Printf("结果: %d\n", result)

	result = compute(10, 4, subtract)
	fmt.Printf("结果: %d\n", result)

	// 3. 函数作为返回值
	fmt.Println("\n3. 函数作为返回值:")
	addOp := getOperation("add")
	subtractOp := getOperation("subtract")
	multiplyOp := getOperation("unknown") // 默认返回乘法

	fmt.Printf("5 + 3 = %d\n", addOp(5, 3))
	fmt.Printf("5 - 3 = %d\n", subtractOp(5, 3))
	fmt.Printf("5 * 3 = %d\n", multiplyOp(5, 3))

	// 4. 闭包
	fmt.Println("\n4. 闭包示例:")
	double := makeMultiplier(2)
	triple := makeMultiplier(3)

	fmt.Printf("double(5) = %d\n", double(5))
	fmt.Printf("triple(5) = %d\n", triple(5))

	// 5. 函数集合
	fmt.Println("\n5. 函数集合:")
	for name, op := range operations {
		result := op(10, 5)
		fmt.Printf("10 %s 5 = %d\n", name, result)
	}

	// 6. 高阶函数应用 - 过滤和映射
	fmt.Println("\n6. 高阶函数应用:")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// 过滤偶数
	evens := filter(numbers, func(n int) bool {
		return n%2 == 0
	})
	fmt.Printf("偶数: %v\n", evens)

	// 映射为平方
	squares := mapSlice(numbers, func(n int) int {
		return n * n
	})
	fmt.Printf("平方: %v\n", squares)
}

// 高阶函数：过滤
func filter(slice []int, predicate func(int) bool) []int {
	var result []int
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// 高阶函数：映射
func mapSlice(slice []int, transform func(int) int) []int {
	result := make([]int, len(slice))
	for i, v := range slice {
		result[i] = transform(v)
	}
	return result
}
