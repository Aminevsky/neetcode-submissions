func isPalindrome(s string) bool {
	if len(s) == 1 {
		return true
	}

	var runes []rune
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			runes = append(runes, r)
		} else if r >= 'A' && r <= 'Z' {
			lowerRune := 'a' + (r - 'A')
			runes = append(runes, lowerRune)
		}
	}

	i := 0
	j := len(runes) - 1
	for i < j {
		if runes[i] != runes[j] {
			return false
		}

		i++
		j--
	}

	return true
}
