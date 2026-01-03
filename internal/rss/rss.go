package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	rssFeed := RSSFeed{}

	getFeedRequest, err := http.NewRequestWithContext(ctx, "GET", feedUrl, nil)
	if err != nil {
		return &rssFeed, err
	}
	getFeedRequest.Header.Set("User-agent", "gator")
	client := http.Client{}

	res, err := client.Do(getFeedRequest)
	if err != nil {
		return &rssFeed, err
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return &rssFeed, err
	}

	err = xml.Unmarshal(data, &rssFeed)
	if err != nil {
		return &rssFeed, err
	}

	rssFeed.Channel.Title = html.UnescapeString(rssFeed.Channel.Title)
	rssFeed.Channel.Description = html.UnescapeString(rssFeed.Channel.Description)

	for _, item := range rssFeed.Channel.Item {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}

	return &rssFeed, nil
}
