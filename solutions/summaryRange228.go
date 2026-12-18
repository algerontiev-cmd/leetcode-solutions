package solutions

import "strconv"

// [0, 1, 2, 4, 5, 7]

func SummaryRanges(nums []int) []string {
	var start int
	result := []string{}
	for i := 1; i <= len(nums); i++ {
		if i == len(nums) || nums[i]-1 != nums[i-1] {
			if nums[start] == nums[i-1] {
				result = append(result, strconv.Itoa(nums[start]))
			} else {
				result = append(result, strconv.Itoa(nums[start])+"->"+strconv.Itoa(nums[i-1]))
			}
			if i < len(nums) {
				start = i
			}
		}
	}

	return result
}
