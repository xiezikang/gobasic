package main

func twoSum(nums []int, target int) []int {
	nummap := make(map[int]int)
	for i, num := range nums {
		complete := target - num
		if j, exist := nummap[complete]; exist {
			return []int{j, i}

		}
		nummap[num] = i
	}
	return []int{}
}

func twoSum1(nums []int, target int) []int {
	set := make(map[int]int)
	for i, num := range nums {
		if v, ok := set[target-num]; ok {
			return []int{v, i}
		}
		set[num] = i
	}
	return []int{-1, -1}
}
