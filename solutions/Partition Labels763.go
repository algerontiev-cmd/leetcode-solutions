// package solutions

// // You are given a string s. We want to partition the string into as many parts as possible so that each letter appears in at most one part. For example, the string "ababcc" can be partitioned into ["abab", "cc"], but partitions such as ["aba", "bcc"] or ["ab", "ab", "cc"] are invalid.

// // Note that the partition is done so that after concatenating all the parts in order, the resultant string should be s.

// // Return a list of integers representing the size of these parts.

// // Example 1:

// // Input: s = "ababcbacadefegdehijhklij"
// // Output: [9,7,8]
// // Explanation:
// // The partition is "ababcbaca", "defegde", "hijhklij".
// // This is a partition so that each letter appears in at most one part.
// // A partition like "ababcbacadefegde", "hijhklij" is incorrect, because it splits s into less parts.
// // Example 2:

// // Input: s = "eccbbbbdec"
// // Output: [10]

// //принимаем строку и возвращаем длину таких партиций, в которых символы не пересекаются
// //Время - O(n), 2 прохода 
// //Память - O(1)
// func PartitionLabels(s string) []int {
// 	//создаём мапу с последними индексами для каждого символа
// 	last := make(map[rune]int)
// 	for i, char := range s {
// 		last[char] = i
// 	}

// 	start, end := 0, 0
// 	result := []int{}

// 	for i, char := range s {
// 		//расширяем диапазон с каждым включенным символом
// 		end = max(end, last[char])
// 		//когда дошли до конца добавляем в результат и передвигаем старт на следующий символ
// 		if i == end {
// 			result = append(result, end-start+1)
// 			start = i + 1
// 		}
// 	}
// 	return result
// }
