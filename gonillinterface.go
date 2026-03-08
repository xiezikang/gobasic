package main

import "fmt"

type Adder interface {
	add()
}
type AdderImpl struct {
	sum int
}

func (adder *AdderImpl) add() {
	fmt.Printf("Sum: %d\n", adder.sum)
}

//func main() {
//	var a Adder
//	if a != nil {
//		a.add()
//	} else {
//		fmt.Println("接口 a 是 nil，无法调用方法")
//	}
//	adder := AdderImpl{sum: 10}
//	a = &adder
//	a.add()
//}
