func topKFrequent(nums []int, k int) []int {
	// キーは出現する数字、値は出現回数
	m := map[int]int{}

	// 最大出現回数
	maxFrequency := 0

	for _, n := range nums {
		m[n]++

		if m[n] > maxFrequency {
			maxFrequency = m[n]
		}
	}

	// 出現回数ごとに数字をまとめる。
	// 添字は出現回数、中身は出現する数字のスライス
	frequencies := make([][]int, maxFrequency)
	for mk, mv := range m {
		frequencies[mv-1] = append(frequencies[mv-1], mk)
	}

	ret := []int{}

	i := maxFrequency - 1
	j := 0
	for j < k {
		if len(frequencies[i]) > 0 {
			for _, n := range frequencies[i] {
				ret = append(ret, n)
				j++
			}
		}
		i--
	}

	return ret
}
