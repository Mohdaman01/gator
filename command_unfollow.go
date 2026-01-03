package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mohdaman01/gator/internal/database"
)

func handleUnfollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("the Unfollow command expects a one argument, the feed url.")
	}

	feed_url := cmd.Arguments[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), feed_url)
	if err != nil {
		return err
	}

	feed_id := feed.ID

	removeFeedParams := database.RemoveFeedFollowParams{
		UserID: currentUser.ID,
		FeedID: feed_id,
	}

	err = s.db.RemoveFeedFollow(context.Background(), removeFeedParams)
	if err != nil {
		return err
	}

	fmt.Println("Feed Unfollowed!!")

	return nil
}
