package datasource

import (
	"context"
	"errors"
	"tictactoe/internal/domain"
)

type GameServicesImpl struct {
	repo GameRepository
}

func NewGameService(repo GameRepository) domain.GameServices {
	return &GameServicesImpl{
		repo: repo,
	}
}

func (s *GameServicesImpl) CalculateNextMove(ctx context.Context, game *domain.Game) (*domain.Game, error) {
	row, col := domain.FindBestMove(game.Board)
	if row != -1 && col != -1 {
		game.Board[row][col] = 2
	}

	err := s.repo.Save(ctx, game)
	if err != nil {
		return nil, err
	}

	return game, nil
}

func (s *GameServicesImpl) ValidateMove(ctx context.Context, oldGame, newGame *domain.Game) error {
	playerCount := 0
	botCount := 0
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			oldVal := oldGame.Board[i][j]
			newVal := newGame.Board[i][j]
			if oldVal != 0 && oldVal != newVal {
				return errors.New("invalid move: previous turns cannot be changed")
			}
			if newVal == 1 {
				playerCount++
			}else if newVal == 2 {
				botCount++
			}
		}
	}

	if playerCount < botCount || playerCount > botCount + 1 {
		return errors.New("invalid move: you must make your first")
	}

	return nil
}

func (s *GameServicesImpl) CheckGameStatus(board domain.Board) (int, bool) {
	score := domain.EvaluateBoard(board)
	if score == 10 {
		return 2, true
	}
	if score == -10 {
		return 1, true
	}

	if !domain.HasEmptyCells(board) {
		return 3, true
	}
	return 0, false
}

func (s *GameServicesImpl) GetGame(ctx context.Context, id string) (*domain.Game, error) {
	return s.repo.GetById(ctx, id)
}
