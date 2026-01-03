package main

import (
	"context"
	"fmt"

	"github.com/Mohdaman01/gator/internal/database"
)

func handleFollowing(s *state, cmd command, currentUser database.User) error {

	feedFollows, err := s.db.GetFeedFollowsByUserId(context.Background(), currentUser.ID)
	if err != nil {
		return err
	}

	for _, feedFollow := range feedFollows {
		feedinfo, err := s.db.GetFeedById(context.Background(), feedFollow.FeedID)
		if err != nil {
			return err
		}
		fmt.Printf("%s", feedinfo.Name)
	}
	return nil
}
