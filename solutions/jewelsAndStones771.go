package solutions

func JewelsAndStones(jewels, stones string) int {
	jewelsMap := map[rune]struct{}{}
	countJewel := 0
	for _, jewel := range jewels {
		jewelsMap[jewel] = struct{}{}
	}
	for _, stone := range stones {
		if _, ok := jewelsMap[stone]; ok {
			countJewel++
		}
	}
	
	return countJewel
}
