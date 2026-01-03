package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mohdaman01/gator/internal/database"
	"github.com/Mohdaman01/gator/internal/rss"
)

func handleAgg(s *state, cmd command) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("The Commmand agg need one argument: time_between_reqs like 1s, 1m or 1h")
	}
	duration_string := cmd.Arguments[0]
	time_between_reqs, err := time.ParseDuration(duration_string)
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v", time_between_reqs)
	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
	// return nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	markFeedParams := database.MarkFeedFetchedParams{
		ID:            feed.ID,
		UpdatedAt:     time.Now(),
		LastFetchedAt: time.Now(),
	}

	err = s.db.MarkFeedFetched(context.Background(), markFeedParams)
	if err != nil {
		return err
	}

	feedData, err := rss.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, item := range feedData.Channel.Item {
		fmt.Println(item.Title)
	}

	return nil
}
