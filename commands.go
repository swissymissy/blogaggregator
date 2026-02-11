package main

import (
	"fmt"
	"context"
	"time"
	"errors"
	"database/sql"
	"log"
	"strings"
	"strconv"

	"github.com/google/uuid"
	"github.com/swissymissy/blogaggregator/internal/database"
)

// command handler
type command struct {
	Name string
	Args []string
}

// list of registered commands
type commands struct {
	Cmnd map[string]func(*state, command) error 
}

func handlerLogin( s *state, cmd command) error {

	// checking user's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing username")
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("one username only")
	}

	name := cmd.Args[0]
	// check if user exist in db
	_, err := s.db.GetUser(context.Background(), name)
	if errors.Is(err , sql.ErrNoRows){
		// user is not in db
		return fmt.Errorf("user does not exist: %w", err)
	} 
	if err != nil {
		// some other DB error
		return err 
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("error setting username")
	}

	fmt.Printf("Login as %s!\n", name)
	return nil 

}

func handlerRegister(s *state, cmd command) error {

	//checking usr's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing argument")
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("one argument only")
	}

	name := cmd.Args[0]

	// check if user already exist in db
	_, err := s.db.GetUser(context.Background(), name)
	if err == nil {
		// user already exist
		return fmt.Errorf("user %s already exists", name)
	}
	if !errors.Is(err , sql.ErrNoRows){
		// if it is not sql.ErrNoRows error, it's some other DB error
		return err
	}

	// user does not exist yet, safe to create new one
	id := uuid.New()
	now := time.Now()

	userParams := database.CreateUserParams{
		ID: id,
		CreatedAt: now,
		UpdatedAt: now,
		Name: name,
	}

	newUser, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("error creating new user: %w", err)
	}
	
	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("error setting username: %w", err)
	}

	fmt.Printf("user %s created: %+v\n", name, newUser)
	return nil 
}

// reset the database
func handlerReset(s *state, cmd command) error {

	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error resetting database: %w", err)
	}
	fmt.Println("Database is reset successfully!")
	return nil 
}

// list all users in database. show which user is current one
func handlerUsers(s *state, cmd command) error {

	data, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting list of users: %w", err)
	}

	for _, user := range data  {
		if user.Name == s.cfg.CurrentUsername {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

// fetch a feed from a given URL
func handlerAgg( s *state, cmd command) error {

	// checking usr's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing a duration")
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("only one duration")
	}

	time_between_reqs := cmd.Args[0]
	tme, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return fmt.Errorf("error parsing time duration: %w", err)
	}

	ticker := time.NewTicker(tme)
	fmt.Printf("Collecting feeds every %v\n", tme)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			log.Printf("Coundn't collect feed: %v", err)
		}
	}

	return nil
}

// privated helper function for handlerAgg. Fetch the feed and print the titles
func scrapeFeeds(s *state) error {
	// get next feed to fetch from DB
	nextFeed, err :=  s.db.GetNextFeedToFetch(context.Background()) 
	if err != nil {
		return fmt.Errorf("error getting next feed to fetch: %w", err)
	}

	// update in feeds table that feed is just fetched
	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return fmt.Errorf("error marking fetched feed: %w", err)
	}

	// fetch the feed 
	rssFeed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return fmt.Errorf("error fetching next feed: %w", err)
	}

	// store items in database
	fmt.Println("Storing Items in database...")
	for _, eachItem := range rssFeed.Channel.Item{

		pubDate := sql.NullTime{}
		if tme, err := time.Parse(time.RFC1123Z, eachItem.PubDate); err == nil {
			pubDate = sql.NullTime{
				Time: tme,
				Valid: true,
			}
		}
		
		newPost := database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title: sql.NullString{
				String: eachItem.Title,
				Valid: eachItem.Title != "",
			},
			Url: eachItem.Link,
			Description: sql.NullString{
				String: eachItem.Description,
				Valid: eachItem.Description != "",
			},
			PublishedAt: pubDate,
			FeedID: nextFeed.ID,
		}

		_, err := s.db.CreatePost( context.Background(), newPost )
		// if the error is complaining about unique url, just ignore it
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			fmt.Printf("error storing Items in database: %s", err)
			continue
		}
	
	}

	return nil
}

// adding new feed in table feeds
func handleraddFeed(s *state, cmd command, user database.User) error {
	//checking usr's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing argument")
	} else if len(cmd.Args) > 2 {
		return fmt.Errorf("too many arguments")
	} else if len(cmd.Args) < 2 {
		return fmt.Errorf("missing name or url")
	}

	cur_userID := user.ID 
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	// create feed struct
	feedParam := database.CreateFeedsParams {
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: feedName,
		Url: feedURL,
		UserID: cur_userID,
	}

	// add new feed to the table
	newFeed, err := s.db.CreateFeeds(context.Background(), feedParam)
	if err != nil {
		return fmt.Errorf("error connecting new feed to current user: %w", err)
	}

	// create a new object of feed_follows
	feedfollowParams := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: cur_userID,
		FeedID: feedParam.ID,
	}

	// add new connection of user and new feed in feed_follows. user now follow this new added feed
	_, err = s.db.CreateFeedFollow(context.Background(), feedfollowParams)
	if err != nil {
		return fmt.Errorf("error following feed: %w", err)
	}
	fmt.Println("New Feed Added:")
	fmt.Println(newFeed)
	fmt.Printf("%s has followed %s successfully!\n", user.Name, feedName)
	
	return nil

}

// prints all the feeds in the database to console
func handlerFeeds( s *state, cmd command) error {
	allFeeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting all feeds from db: %w", err)
	}

	for _, eachFeed := range allFeeds{
		fmt.Printf("Username: %s, Feedname: %s, Url: %s\n", eachFeed.UserName, eachFeed.FeedName, eachFeed.Url)
	}

	return nil 
}

// connect user to a feed when user follows a feed.
func handlerFollow(s *state, cmd command, user database.User) error {

	// checking usr's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing an URL")
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("only one URL")
	}

	url := cmd.Args[0]

	// search feed in feeds table based on given url
	foundFeed, err := s.db.FindFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("feed not found in feeds table: %w", err)
	}

	feedfollowParams := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: user.ID,
		FeedID: foundFeed.ID,
	}

	// create a row of user and feed in feed_follows table
	ffRow, err := s.db.CreateFeedFollow(context.Background(), feedfollowParams)
	if err != nil {
		return fmt.Errorf("error following feed: %w", err)
	}

	fmt.Printf("%s has followed %s successfully!\n", ffRow.UserName, ffRow.FeedName)
	return nil 
}

// print all names of the feeds the current user is following
func handlerFollowing(s *state, cmd command, user database.User) error {

	feedList, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error getting list of feeds: %w", err)
	}

	if len(feedList) == 0 {
		fmt.Println("You haven't followed any feed yet!")
		return nil
	}

	fmt.Println("Following Feeds:")
	for _, eachItem := range feedList{
		fmt.Printf("%s\n", eachItem.FeedName)
	}

	return nil 

}

// deletes a row in feed_follow table as user unfollows a feed
func handlerUnfollow(s *state, cmd command, user database.User) error {
	// checking usr's input
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing an URL")
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("only one URL")
	}

	url := cmd.Args[0]
	// retrieve feed object from feeds table based on given url
	feed, err := s.db.FindFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error finding feed: %w", err)
	}

	unfllow := database.DelFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DelFollow(context.Background(), unfllow)
	if err != nil {
		return fmt.Errorf("Error unfollowing feed: %w", err)
	}
	fmt.Printf("Unfollow feed %s successfully!\n", feed.Name)
	return nil 
}

// print posts in the terminal
func handlerBrowse(s *state, cmd command, user database.User) error {
	defaultLim := 2
	var limit int32
	if len(cmd.Args) == 0 {
		limit = int32(defaultLim)
	} else if len(cmd.Args) > 1 {
		return fmt.Errorf("enter one limit")
	} else {
		val, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = int32(val)
	}

	printPost := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: limit,
	}

	postList, err := s.db.GetPostsForUser(context.Background(), printPost)
	if err != nil {
		return fmt.Errorf("error getting post from db: %w", err)
	}
	// print post
	for _, eachPost :=  range postList{
		fmt.Printf("Title: %s\n", eachPost.Title.String)
		fmt.Printf("Published At: %v\n", eachPost.PublishedAt.Time)
		fmt.Printf("Description: %s\n", eachPost.Description.String)
	}
	return nil

}


// ==========================================================================================

// command run
func (c *commands) run(s *state, cmd command) error {
	
	if rcmnd, ok := c.Cmnd[cmd.Name]; ok {
		err := rcmnd(s, cmd)
		if err != nil {
			return fmt.Errorf("error executing run: %w", err)
		}
		return nil 
	} else {
		return fmt.Errorf("invalid command")
	}
}

// command register
func (c * commands) register(name string, f func(*state, command) error ) {
	c.Cmnd[name] = f
}