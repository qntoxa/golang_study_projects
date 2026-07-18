package di

import (
	"sync"
	"tictactoe/internal/datasource"
	"tictactoe/internal/web"

	"go.uber.org/fx"
)

func NewStorage() *sync.Map {
	return &sync.Map{}
}

var Module = fx.Options(
	fx.Provide(
		NewStorage,
		datasource.NewMemoryGameRepository,
		datasource.NewGameService,
		web.NewGameHandler,
	),
)
