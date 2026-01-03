package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mohdaman01/gator/internal/database"
	"github.com/google/uuid"
)

func handleFollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("This Command need a single argument: Feed URL")
	}
	url := cmd.Arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	feed_id := feed.ID

	currentUser_id := currentUser.ID

	followFeedParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser_id,
		FeedID:    feed_id,
	}

	followFeed, err := s.db.CreateFeedFollow(context.Background(), followFeedParams)
	if err != nil {
		return err
	}

	fmt.Printf("Feed: %s | current user: %s", followFeed.FeedName, followFeed.UserName)
	fmt.Println()

	return nil
}
