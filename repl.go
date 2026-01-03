package main

import (
	"errors"
	"fmt"

	"github.com/Mohdaman01/gator/internal/config"
	"github.com/Mohdaman01/gator/internal/database"
)

type state struct {
	db     *database.Queries
	config *config.Config
}

type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	command, ok := c.commands[cmd.Name]
	if !ok {
		return errors.New("Command not found")
	}
	err := command(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
	fmt.Println("Command registered!!")
}
