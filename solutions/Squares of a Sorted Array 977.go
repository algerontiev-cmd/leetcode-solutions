package solutions

// Given an integer array nums sorted in non-decreasing order, return an array of the squares of each number sorted in non-decreasing order.

// Example 1:

// Input: nums = [-4,-1,0,3,10]
// Output: [0,1,9,16,100]
// Explanation: After squaring, the array becomes [16,1,0,9,100].
// After sorting, it becomes [0,1,9,16,100].
// Example 2:

// Input: nums = [-7,-3,2,3,11]
// Output: [4,9,9,49,121]

func module(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

func SortedSquares(nums []int) []int {
	head := len(nums) - 1
	tail := 0
	result := make([]int, len(nums))
	for i := len(nums) - 1; tail <= head; i-- {
		nHead, nTail := nums[head], nums[tail]
		if module(nHead) > module(nTail) {
			result[i] = nHead * nHead
			head--
		} else {
			result[i] = nTail * nTail
			tail++
		}
	}
	return result
}
