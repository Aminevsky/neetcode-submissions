func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	smap := make(map[rune]int)
	tmap := make(map[rune]int)

	for _, c := range s {
		smap[c]++
	}
	
	for _, c := range t {
		tmap[c]++
	}

	for k, v := range smap {
		if v != tmap[k] {
			return false
		}
	}

	return true
}
