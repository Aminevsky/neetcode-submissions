func sortLowercaseLetters(str string) string {
	if len(str) <= 1 {
		return str
	}

	var runes []rune
	for letter := 'a'; letter <= 'z'; letter++ {
		for _, r := range str {
			if r == letter {
				runes = append(runes, r)
			}
		}
	}

	return string(runes)
}

func groupAnagrams(strs []string) [][]string {
	if len(strs) == 1 {
		return [][]string{strs}
	}

	// キーはソート後の文字列、値はアナグラムのスライス
	anagrams := map[string][]string{}

	for _, s := range strs {
		// ソート後の文字列をマップのキーにする。
		sorted := sortLowercaseLetters(s)

		anagrams[sorted] = append(anagrams[sorted], s)
	}

	var ret [][]string
	for _, v := range anagrams {
		ret = append(ret, v)
	}

	return ret
}
