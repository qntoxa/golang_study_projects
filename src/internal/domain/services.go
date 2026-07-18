package domain

import "context"

type GameServices interface {
	CalculateNextMove(ctx context.Context, game *Game) (*Game, error)	//вычисление хода компьютера через агоритм Минимакс
	ValidateMove(ctx context.Context, oldGame, newGame *Game) error 	//роверяет не изменились ли старые ходы на поле
	CheckGameStatus(board Board) (int, bool)							//проверяет закончилась ли игра
	GetGame(ctx context.Context, id string) (*Game, error)
}