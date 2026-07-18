package web

import (
	"github.com/google/uuid"
	"tictactoe/internal/domain"
)

func ToDomain (idStr string, req *GameRequest) (*domain.Game, error){
	parsedID, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	var domainBoard domain.Board
	for i := 0; i < 3; i++ {
		for j :=0; j <3; j ++ {
			domainBoard[i][j] = req.Board[i][j]
		}
	}
	return &domain.Game{
		ID:		parsedID,
		Board:	domainBoard,
	}, nil
}

func FromDomain(game *domain.Game, winnerStatus string) *GameResponse {
	var webBoard [3][3]int
	for i := 0; i < 3; i++ {
		for j :=0; j <3; j ++ {
			webBoard[i][j] = game.Board[i][j]
		}
	}

	return &GameResponse{
		ID:		game.ID.String(),
		Board:	webBoard,
		Winner:	winnerStatus,
	}
}