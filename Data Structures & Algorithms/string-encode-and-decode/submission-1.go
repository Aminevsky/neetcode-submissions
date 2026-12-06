type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	ret := ""
	for _, s := range strs {
		// エンコード形式: [文字数]#[文字列]
		ret += fmt.Sprintf("%d#%s", len(s), s)
	}
	return ret
}

func (s *Solution) Decode(encoded string) []string {	
	headerDigits := []rune{} // ヘッダーの数字蓄積用
	isHeader := true // ヘッダー読み取り中か
	scanNum := 0 // 読み取る文字列の長さ
	ret := []string{} // 返却結果
	tmp := []rune{} // 一時保存用変数

	r := []rune(encoded)
	for i := 0; i < len(r); i++ {
		if isHeader {
			// 数字ならヘッダーの読み取り継続
			if r[i] >= '0' && r[i] <= '9' {
				headerDigits = append(headerDigits, r[i])
			}
			// '#'を見つけたらヘッダーの読み取り終了
			if r[i] == '#' {
				isHeader = false
				scanNum, _ = strconv.Atoi(string(headerDigits))
				headerDigits = nil

				// 文字列の長さが0のときは、空文字を追加して、
				// すぐにヘッダー読み取りへ復帰
				if scanNum == 0 {
					ret = append(ret, "")
					isHeader = true
				}
			}
		} else {
			// 文字を蓄積していく
			tmp = append(tmp, r[i])
			scanNum--

			// 全文字を読み取ったらスライスへ追加し、
			// ヘッダー読み取りへ切り替える
			if scanNum <= 0 {
				ret = append(ret, string(tmp))
				isHeader = true
				tmp = nil
			}
		}
	}

	return ret
}
