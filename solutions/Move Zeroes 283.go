package solutions

// Given an integer array nums, move all 0's to the end of it while maintaining the relative order of the non-zero elements.

// Note that you must do this in-place without making a copy of the array.

// Example 1:

// Input: nums = [0,1,0,3,12]
// Output: [1,3,12,0,0]
// Example 2:

// Input: nums = [0]
// Output: [0]

func MoveZeroes(nums []int) []int {
	reader := 0
	writer := 0

	for writer < len(nums) {
		if reader < len(nums) {
			if nums[reader] != 0 {
				nums[writer] = nums[reader]
				writer++
			}
			reader++
		} else {
			nums[writer] = 0
			writer++
		}
	}
	return nums
}
//Первое решение без подсказок. Предоптимальное
//Можно переписать через свапы, это исключит промежуточное хранение дублей. Но чот я не хочу углублятся в решения не улучшающие ассимптотику
