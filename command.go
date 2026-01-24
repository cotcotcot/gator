package main

import(
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	"time"
	"errors"
	"context"
	"github.com/google/uuid"

)

type state struct{
	cfg *config.Config
	db  *database.Queries
}

type command struct{
	Name string
	Args []string
}

type commands struct{
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error{
	if s == nil{
		return errors.New("No state was given")
	}
	function, exist := c.handlers[cmd.Name]
	if !exist {
		return errors.New("No such command exist")

	}
	return function(s, cmd)


}
func (c *commands) register(name string, f func(*state, command) error) {
	if name == "" {
		fmt.Println("registring command: no command was given")
	}
	if f == nil {
		fmt.Println("registring command: no function was given")
	}

	c.handlers[name] = f

}

func handlerFollow(s *state, cmd command) error{
        if len(cmd.Args) < 1 {
		return errors.New("addfeed need the feed url and name as argument")
	}

	if s == nil {
		return errors.New("No state was given as parameter")
	}
	url := cmd.Args[0]
	
	username := s.cfg.CurrentUserName

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	feed, err := s.db.GetFeedsByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("could’t find the feed: %w", err)
	}


	feed_follow, err:= s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:   user.ID,
		FeedID:   feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	fmt.Printf("Feed %s added successfully to user %s.", feed_follow.Name, feed_follow.UserName)
	fmt.Println(feed)
	return nil

}	

func handlerFollowing(s *state, cmd command) error{
	if s == nil {
		return errors.New("No state was given as parameter")
	}
	username := s.cfg.CurrentUserName

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	fmt.Println("User feeds:")
	for _, feed:= range feeds{
		fmt.Println("=== %s",feed.Name)
	}
	return nil

}	

func handlerAddFeed(s *state, cmd command) error{
        if len(cmd.Args) < 2 {
		return errors.New("addfeed need the feed url and name as argument")
	}

	if s == nil {
		return errors.New("No state was given as parameter")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]
	
	username := s.cfg.CurrentUserName

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:	   url,
		UserID:   user.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	fmt.Println("Feed created successfully:")
	fmt.Println(feed)

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		FeedID:   feed.ID,
		UserID:   user.ID,
	})
	if err!= nil{
		return err 
	}

	return nil

}	

func handlerRegister(s *state, cmd command) error{
        if len(cmd.Args) == 0 {
		return errors.New("login need the user name as argument")
	}

	if s == nil {
		return errors.New("No state was given as parameter")
	}
	name := cmd.Args[0]

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User created successfully:")
	printUser(user)
	return nil

}	

func handlerLogin(s *state, cmd command) error{
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User switched successfully!")
	return nil
}

func printUser(user database.User) {
	fmt.Printf(" * ID:      %v\n", user.ID)
	fmt.Printf(" * Name:    %v\n", user.Name)
}

func handlerGetFeeds(s *state, cmd command) error{
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}
	fmt.Println("            Name           |            url              |    user name   ")
	for _, feed:= range feeds{
		name:= feed.Name
		url:= feed.Url
		username:= feed.UserName

		fmt.Printf("%20s|%20s|%20s\n", name, url, username)
	}		
	return nil
}

func handlerGetUsers(s *state, cmd command) error{
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	current:= s.cfg.CurrentUserName
	affCurrent:=""
	for _, user:= range users{
		if user.Name == current {
			affCurrent= fmt.Sprintf(" (current)")
		}else{
			affCurrent = ""
		}

		fmt.Printf(" * Name:    %v%s\n", user.Name, affCurrent)
	}		
	return nil
}

func handlerReset(s *state, cmd command) error{
	err := s.db.Reset(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't reset the db")
	}
	return nil
}

func handlerAgg(s *state, cmd command) error{
	url := "https://www.wagslane.dev/index.xml"
	feed,err := fetchFeed(context.Background(), url)
	if err!=nil{
		return err}
		
	fmt.Println(*feed)
	return nil
}












