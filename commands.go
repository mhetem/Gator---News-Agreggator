package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mhetem/gator/internal/config"
	"github.com/mhetem/gator/internal/database"
)

type State struct {
	db     *database.Queries
	CfgPtr *config.Config
}

type Command struct {
	Name     string
	Argument []string
}

type Commands struct {
	CommandNames map[string]func(*State, Command) error
}

func (c *Commands) run(s *State, cmd Command) error {
	value, ok := c.CommandNames[cmd.Name]
	if !ok {
		return fmt.Errorf("command not found")
	}
	err := value(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *Commands) register(name string, f func(*State, Command) error) {
	_, ok := c.CommandNames[name]
	if ok {
		fmt.Println("Command already registered")
		return
	}
	c.CommandNames[name] = f
}

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.db.GetUser(context.Background(), s.CfgPtr.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}

func scrapeFeeds(s *State) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}
	fetched, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, item := range fetched.Channel.Item {
		parsedPubat, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			parsedPubat, err = time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				continue
			}
		}
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: parsedPubat,
			FeedID:      feed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("couldn't create post: %v", err)
			continue
		}
	}

	return nil
}

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Argument) == 0 {
		return fmt.Errorf("no argument in the command")
	}

	_, err := s.db.GetUser(context.Background(), cmd.Argument[0])
	if err != nil {
		return err
	}

	err = s.CfgPtr.SetUser(cmd.Argument[0])
	if err != nil {
		return err
	}

	fmt.Println("User set")
	return nil
}

func handlerRegister(s *State, cmd Command) error {
	if len(cmd.Argument) == 0 {
		return fmt.Errorf("no argument in the command")
	}

	createdUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Argument[0],
	})
	if err != nil {
		return err
	}
	fmt.Printf("New user created: %v\n", createdUser)

	err = s.CfgPtr.SetUser(createdUser.Name)
	if err != nil {
		return err
	}

	fmt.Println("User set")
	return nil
}

func handlerReset(s *State, cmd Command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Table reset!")
	return nil
}

func handlerUsers(s *State, cmd Command) error {
	slice, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range slice {
		if user.Name == s.CfgPtr.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
			fmt.Printf("* %v\n", user.Name)
		}
	}

	return nil
}

func handlerAgg(s *State, cmd Command) error {
	if len(cmd.Argument) < 1 {
		return fmt.Errorf("not enough arguments in the command")
	}
	time_between_reqs, err := time.ParseDuration(cmd.Argument[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", time_between_reqs)
	ticker := time.NewTicker(time_between_reqs)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Argument) < 2 {
		return fmt.Errorf("not enough arguments in the command")
	}

	newFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Argument[0],
		Url:       cmd.Argument[1],
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}
	ff, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    newFeed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("%v\n%v\n", newFeed, ff)

	return nil
}

func handlerFeeds(s *State, cmd Command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("%v\n", feed.Name)
		fmt.Printf("%v\n", feed.Url)
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("%v\n", user.Name)
	}
	return nil
}

func handlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Argument) == 0 || len(cmd.Argument) > 1 {
		return fmt.Errorf("must provide exactly one URL")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.Argument[0])
	if err != nil {
		return err
	}

	ff, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("%v\n%v\n", ff.FeedName, ff.UserName)
	return nil
}

func handlerFollowing(s *State, cmd Command, user database.User) error {
	if len(cmd.Argument) != 0 {
		return fmt.Errorf("command does not take arguments")
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("%v\n", feed.FeedName)
	}

	return nil
}

func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Argument) < 1 {
		return fmt.Errorf("must provide exactly one URL")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.Argument[0])
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("%v Unfollowed\n", feed.Name)
	return nil
}

func handlerBrowse(s *State, cmd Command, user database.User) error {
	var limit int32
	limit = 2
	if len(cmd.Argument) == 1 {
		atoi, err := strconv.Atoi(cmd.Argument[0])
		if err != nil {
			return err
		}
		limit = int32(atoi)
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("%v\n%v\n%v\n", post.Title, post.Url, post.PublishedAt)
	}
	return nil
}
