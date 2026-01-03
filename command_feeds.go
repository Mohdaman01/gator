package main

import (
	"context"
	"fmt"
)

func handleFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("%s - %s - %s", feed.Name, feed.Url, user.Name)
	}
	return nil
}
