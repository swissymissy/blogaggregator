package main 

import (
	"fmt"
	"context"

	"github.com/swissymissy/blogaggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func (s *state, cmd command) error {
		// retrieve user from database
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
		if err != nil {
			return fmt.Errorf("Error getting user: %w", err)
		}
		return handler(s, cmd, user)
	}
}