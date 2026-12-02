package main

import (
	"context"
	"fmt"
)

func handlerListFeed(s *state, cmd command) error {
	feeds, err := s.db.ListFeed(context.Background())
	if err != nil {
		return fmt.Errorf("No feeds")
	}

	for _, feed := range feeds {
		fmt.Printf("%s\n", feed.Name)
		fmt.Printf("%s\n", feed.Url)
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("no user found")
		} else {
			fmt.Printf("%s\n", user.Name)
		}
	}
	return nil
}
