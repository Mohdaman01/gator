package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mohdaman01/gator/internal/database"
	"github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Arguments) <= 0 {
		return errors.New("the login handler expects a single argument, the username.")
	}
	username := cmd.Arguments[0]

	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}

	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}

	s.config.SetUser(user.Name)
	fmt.Println("New User is Created!!!")
	fmt.Print(user)
	fmt.Println()

	return nil
}
