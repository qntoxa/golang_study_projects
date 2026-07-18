package datasource

import (
	"context"
	"errors"
	"sync"
	"tictactoe/internal/domain"
)

type GameRepository interface {
	Save(ctx context.Context, game *domain.Game) error
	GetById(ctx context.Context, id string) (*domain.Game, error)
}

type MemoryGameRepository struct {
	storage *sync.Map
}

func NewMemoryGameRepository(storage *sync.Map) GameRepository {
	return &MemoryGameRepository{
		storage: storage,
	}
}

func (r *MemoryGameRepository) Save(ctx context.Context, game *domain.Game) error {
	// 1. Переводим доменную модель в схему БД с помощью маппера
	schema := FromDomain(game)

	// 2. Сохраняем схему в sync.Map
	r.storage.Store(schema.ID, schema)
	return nil
}

func (r *MemoryGameRepository) GetById(ctx context.Context, id string) (*domain.Game, error) {
	val, ok := r.storage.Load(id)
	if !ok {
		return nil, errors.New("game not found")
	}

	// Достаем схему, которую мы сохранили
	schema, ok := val.(*DBGame)
	if !ok {
		return nil, errors.New("failed to cast interface to GameSchema")
	}

	// 3. Переводим схему обратно в доменную модель и возвращаем
	return ToDomain(schema)
}
