package domain


//проверяет есть ли победитель
func EvaluateBoard(b Board) int {
	//проверка по строкам
	for row := 0; row < 3; row ++ {
		if b[row][0] != 0 && b[row][0] == b[row][1] && b[row][1] == b[row][2]{
			if b[row][0] == 2 {
				return 10 // победа компьютера
			}
			return -10 //победа игрока
		}
	}

	// проверка по столбцам
	for column := 0; column < 3; column ++ {
		if b[0][column] != 0 && b[0][column] == b[1][column] && b[1][column] == b[2][column]{
			if b[0][column] == 2 {
				return 10 // победа компьютера
			}
			return -10 //победа игрока
		}
	}

	//проверка по диагоналям
	if b[0][0] != 0 && b[0][0] == b[1][1] && b[1][1] == b[2][2]{
		if b[0][0] == 2 {
			return 10
		}
		return -10
	}

	if b[0][2] != 0 && b[0][2] == b[1][1] && b[1][1] == b[2][0]{
		if b[0][2] == 2 {
			return 10
		}
		return -10
	}
	return 0
}

func HasEmptyCells(b Board) bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b[i][j] == 0 {return true}
		}
	}
	return false
}


func minimax(b Board, depth int, isMax bool) int{
	score := EvaluateBoard(b)

	if score == 10 {
		return score - depth
	}
	if score == -10 {
		return score + depth
	}

	if !HasEmptyCells(b){
		return 0
	}

	if isMax {
		best := -1000
		
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if b[i][j] == 0 {
					b[i][j] = 2
					val := minimax(b, depth+1, false)

					if val > best {
						best = val
					}

					b[i][j] = 0
				}
			}
		}
		return best
	} else {
		best := 1000

		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if b[i][j] == 0 {
					b[i][j] = 1
					val := minimax(b, depth + 1, true)
					if val < best {
						best = val
					}
					b[i][j] = 0
				}
			}
		}
		return best
	}
}

func FindBestMove(b Board) (int, int) {
	bestVal := -1000
	bestRow := - 1
	bestCol := - 1

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b[i][j] == 0 {
				b[i][j] = 2

				moveVal := minimax(b, 0, false)

				b[i][j] = 0

				if moveVal > bestVal {
					bestRow = i
					bestCol = j
					bestVal = moveVal
				}
			}
		}
	}
	return bestRow, bestCol
}