package api

import (
	"context"

	"github.com/wmag19/personal-api/cmd/db"
)

// type Server struct {
// 	Db *db.Queries
// }

// func NewServer(d db.DBTX) *Server {
// 	return &Server{Db: db.New(d)}
// }

// Store represents the DB operations the handlers need.
// Keep this small and focused so it's easy to mock in tests.
type Store interface {
	CreateEntry(ctx context.Context, arg db.CreateEntryParams) (db.Metric, error)
}

type Server struct {
	Store Store
}

func NewServer(store Store) *Server {
	return &Server{Store: store}
}
