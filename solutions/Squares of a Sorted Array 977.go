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

func SortedSquares(nums []int) []int {
	right := len(nums) - 1
	left := 0
	result := make([]int, len(nums))
	for i := len(nums) - 1; left <= right; i-- {
		sqrRight := nums[right] * nums[right]
		sqrLeft := nums[left] * nums[left]
		if sqrRight > sqrLeft {
			result[i] = sqrRight
			right--
		} else {
			result[i] = sqrLeft
			left++
		}
	}
	return result
}

//Люди на литкоде сабмитят и пишут гады на log(n) решения, хотя в условии сортированный массив, странно это игнорировать
