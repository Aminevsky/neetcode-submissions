func hasDuplicate(nums []int) bool {
    counts := map[int]int{}

	for _, n := range nums {
		counts[n]++
		if counts[n] > 1 {
			return true
		}
	}

	return false
}
