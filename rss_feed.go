package main

import (
	"fmt"
	"encoding/xml"
	"net/http"
	"context"
	"io"
	"html"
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

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {

	// creating new request
	request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating a new request: %w", err)
	}

	// adding header to request
	request.Header.Set("User-Agent", "gator")

	//create new Client
	client := http.Client{}
	//send the request
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	// read response.Body bytes
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response bytes: %w", err)
	}

	// write the data to an instance of RSSFeed
	var feedData RSSFeed
	err = xml.Unmarshal(data, &feedData)
	if err != nil {
		return nil, fmt.Errorf("error decoding xml bytes: %w", err)
	}

	// decode escaped HTML entities
	feedData.Channel.Title = html.UnescapeString(feedData.Channel.Title)
	feedData.Channel.Description = html.UnescapeString(feedData.Channel.Description)
	
	for i := range feedData.Channel.Item{
		feedData.Channel.Item[i].Title = html.UnescapeString(feedData.Channel.Item[i].Title)
		feedData.Channel.Item[i].Description = html.UnescapeString(feedData.Channel.Item[i].Description)
	}

	return &feedData, nil
}