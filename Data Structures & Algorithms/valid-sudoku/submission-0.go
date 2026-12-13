const MAX_ROW = 9
const MAX_COLUMN = 9

func isValidSudoku(board [][]byte) bool {
	// sub-boxes
	// |-----|
	// |1,2,3|
	// |4,5,6|
	// |7,8,9|
	// |-----|
	subBoxes := make([][]byte, 9)

	// duplicate check (row)
	for i := 0; i < MAX_ROW; i++ {
		m := map[byte]int{}
		
		for j := 0; j < MAX_COLUMN; j++ {
			digit := board[i][j]
			if digit != byte('.') {
				m[digit]++
				if m[digit] > 1 {
					return false
				}

				// for sub-boxes duplocate check
				subBoxIndex := int(i / 3) + int(j / 3) * 3
				subBoxes[subBoxIndex] = append(subBoxes[subBoxIndex], digit)
			}
		}
	}

	// duplicate check (column)
	for i := 0; i < MAX_COLUMN; i++ {
		m := map[byte]int{}

		for j := 0; j < MAX_ROW; j++ {
			digit := board[j][i]
			if digit != byte('.') {
				m[digit]++
				if m[digit] > 1 {
					return false
				}
			}
		}
	}

	// duplicate check (sub-boxes)
	for i := 0; i < len(subBoxes); i++ {
		m := map[byte]int{}

		for j := 0; j < len(subBoxes[i]); j++ {
			digit := subBoxes[i][j]
			m[digit]++
			if m[digit] > 1 {
				return false
			}
		}
	}

	return true
}
