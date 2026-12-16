// https://leetcode.com/problems/daily-temperatures/description/
package main

import (
	"fmt"
)

func main() {
	fmt.Println(dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73}))
	fmt.Println(dailyTemperaturesBrute([]int{73, 74, 75, 71, 69, 72, 76, 73}))
}

func dailyTemperatures(temps []int) []int {
	res := make([]int, len(temps))
	stack := make([]int, 0)
	for index, temp := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < temp {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			res[i] = index - i
		}
		stack = append(stack, index)
	}
	return res
}

func dailyTemperaturesBrute(temps []int) []int {
	res := make([]int, len(temps))
	for i := 0; i < len(temps); i++ {
		for j := i + 1; j < len(temps); j++ {
			if temps[i] < temps[j] {
				res[i] = j - i
				break
			}
		}
	}
	return res
}
