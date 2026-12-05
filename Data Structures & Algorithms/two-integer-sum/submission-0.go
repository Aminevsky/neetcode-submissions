func twoSum(nums []int, target int) []int {
    if len(nums) == 2 {
		return []int{0, 1}
	}

	// マップのキーはnumsの値。マップの値はnumsの位置。
	counts := make(map[int]int, len(nums))

	for i, n := range nums {
		counts[n] = i
	}

	for i, n := range nums {
		diff := target - n

		if j, found := counts[diff]; found && j != i {
			return []int{i, j}
		}
	}

	return []int{}
}
