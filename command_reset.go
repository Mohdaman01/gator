package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.RemoveAllUsers(context.Background())
	if err != nil {
		return err
	}
	err = s.db.RemoveAllFeeds(context.Background())
	if err != nil {
		return err
	}
	err = s.db.RemoveAllFeedFollows(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("All database Reseted!!")
	return nil
}
