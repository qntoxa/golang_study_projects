package datasource

type DBBoard [3][3]int

type DBGame struct {
	ID string
	Board DBBoard
}