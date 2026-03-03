package main

// func plusOne(digits []int) []int { //123
// 	n := len(digits) //3
// 	var carry int = 1
// 	for i := n - 1; i > 0; i-- {
// 		num := digits[i]//当前数组位上的数字
// 		m :=i; //要乘以10的次数
// 		for m >= 0 {
// 			num = num * 10
// 			m--
// 		}
// 		carry += num
// 	}

// 	return carry;

// }
func plusOne(digits []int) []int { //9
	n := len(digits) //1
	for i := n - 1; i >= 0; i-- {
		if digits[i]+1 == 10 {
			digits[i] = 0
			if i == 0 {
				digits = append([]int{1}, digits...)
			}
			continue
		}
		digits[i]++
		return digits

	}
	return digits
}
