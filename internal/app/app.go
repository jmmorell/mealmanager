// Package app holds the use cases and the ports they need from adapters.
package app

import (
	"context"
	"errors"
	"fmt"
)

// ErrNotFound means a resource does not exist. Ports return it as is.
var ErrNotFound = errors.New("not found")

// Database is the port for the persistence layer.
type Database interface {
	Ping(ctx context.Context) error
	IngredientStore
	RecipeStore
	DietStore
}

// Info identifies the running service.
type Info struct {
	Name    string
	Version string
}

// Service runs the application's use cases.
type Service struct {
	db      Database
	version string
}

// NewService returns a Service using db, reporting version as its own.
func NewService(db Database, version string) *Service {
	return &Service{db: db, version: version}
}

// CheckHealth returns an error if the service cannot reach its database.
func (s *Service) CheckHealth(ctx context.Context) error {
	if err := s.db.Ping(ctx); err != nil {
		return fmt.Errorf("check health: %w", err)
	}
	return nil
}

// Info returns the identity of the running service.
func (s *Service) Info() Info {
	return Info{Name: "mealmanager", Version: s.version}
}
