package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mohdaman01/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Arguments) < 2 {
		return errors.New("the addFeed command expects a two argument, the feed name and url.")
	}

	name := cmd.Arguments[0]
	url := cmd.Arguments[1]

	feed_data := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    currentUser.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feed_data)
	if err != nil {
		return err
	}

	feedFollowPrams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowPrams)
	if err != nil {
		return err
	}

	fmt.Print(feed)
	fmt.Println()

	return nil
}
