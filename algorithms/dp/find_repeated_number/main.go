// https://leetcode.com/problems/find-the-duplicate-number/
package main

import "fmt"

func main() {
	nums := []int{1, 3, 4, 2, 1}
	findDuplicate(nums)
}

func findDuplicate(nums []int) int {
	slow := nums[0]
	fast := nums[0]

	for {
		fmt.Println(slow, fast)
		slow = nums[slow]
		fast = nums[nums[fast]]
		if slow == fast {
			break
		}
	}
	slow = nums[0]
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}
	return slow
}
