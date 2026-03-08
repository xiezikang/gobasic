// package main
//
// import "fmt"
//
//	func processValue(i interface{}) int {
//		if i == nil {
//			fmt.Println("值为 nil，无法处理")
//
//		}
//		switch v := i.(type) {
//		case int:
//			fmt.Printf("整数类型：%d，乘以 2 = %d\n", v, v*2)
//		case string:
//			fmt.Printf("字符串类型：%s，长度 = %d\n", v, len(v))
//		case []int:
//			fmt.Printf("切片类型：%v，元素个数 = %d\n", v, len(v))
//		default:
//			fmt.Printf("不支持的类型：%T\n", v)
//		}
//
//		return 0
//	}
//
//	func main() {
//		processValue(10)             // 整数类型：10，乘以 2 = 20
//		processValue("hello")        // 字符串类型：hello，长度 = 5
//		processValue([]int{1, 2, 3}) // 切片类型：[1 2 3]，元素个数 = 3
//		processValue(3.14)           // 不支持的类型：float64
//		processValue(nil)            // 值为 nil，无法处理
//		m := map[string]int{
//			"a": 1,
//			"b": 2,
//		}
//		val, ok := m["a"]
//		fmt.Printf("a 的值为：%d，是否存在：%v\n", val, ok)
//
// }
package main

import "fmt"

// 自定义错误类型
type MyError struct {
	Code int
	Msg  string
}

// 实现 error 接口（Error() string）
func (e *MyError) Error() string {
	return fmt.Sprintf("错误码：%d，信息：%s", e.Code, e.Msg)
}

// 实现 Stringer 接口（复用 Error() 逻辑）
func (e *MyError) String() string {
	return e.Error()
}

func main() {
	err := &MyError{Code: 404, Msg: "资源未找到"}
	// 1. 作为 error 打印
	fmt.Println("错误信息：", err) // 输出：错误信息： 错误码：404，信息：资源未找到
	// 2. 作为普通值打印（调用 String()）
	var v interface{} = err
	fmt.Println("普通值打印：", v) // 输出：普通值打印： 错误码：404，信息：资源未找到
}
