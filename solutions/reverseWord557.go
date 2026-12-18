package solutions

func ReverseWords(s string) string {
	b := []rune(s)
	head, tail := 0, 0
	for i := 0; i <= len(b); i++ {
		if i == len(b) || b[i] == ' ' {
			head = i - 1
			for head > tail {
				b[head], b[tail] = b[tail], b[head]
				head--
				tail++
			}
			if i < len(b) {
				tail = i + 1
			}
		}
	}

	return string(b)
}
