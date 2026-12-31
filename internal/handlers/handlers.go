package handlers

import "github.com/sapiderman/seed-go/internal/connector"

// Handlers wraps all needed connectors
type Handlers struct {
	repo *connector.PgxPool
}

// NewHandlers instantiates myHandler
func NewHandlers(p *connector.PgxPool) *Handlers {
	return &Handlers{repo: p}
}
