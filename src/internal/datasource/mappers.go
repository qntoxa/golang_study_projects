package datasource

import (
	"tictactoe/internal/domain"
	"github.com/google/uuid"
)

// переводит модель из хранилища в бизнес модель
func ToDomain(dbGame *DBGame) (*domain.Game, error) {
	parsedID, err := uuid.Parse(dbGame.ID)
	if err != nil {
		return nil, err
	}

	var domainBoard domain.Board

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			domainBoard[i][j] = dbGame.Board[i][j]
		}
	}
	return &domain.Game{
		ID:    parsedID,
		Board: domainBoard,
	}, nil
}

func FromDomain(game *domain.Game) *DBGame {
	var dbBoard DBBoard
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			dbBoard[i][j] = game.Board[i][j]
		}
	}
	return &DBGame{
		ID:    game.ID.String(),
		Board: dbBoard,
	}
}
