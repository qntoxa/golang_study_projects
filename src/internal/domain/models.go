package domain

import "github.com/google/uuid"

type Board [3][3]int

type Game struct {
	ID uuid.UUID
	Board Board
}