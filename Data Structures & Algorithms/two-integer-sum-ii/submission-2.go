func twoSum(numbers []int, target int) []int {
	if len(numbers) == 2 {
		return []int{1,2}
	}

	l := 0
	r := len(numbers) - 1
	for l < r {
		if numbers[l] + numbers[r] == target {
			return []int{l+1, r+1}
		}

		if numbers[l] + numbers[r] > target {
			r--
		} else {
			l++
		}
	}

	// 解は必ず存在するため、ここに到達することはない。
	return []int{}
}
