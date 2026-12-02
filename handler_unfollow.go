package main

import (
	"context"
	"fmt"

	"github.com/ErisLietus/Blog_aggregator_go/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User)error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}

	feed, err := s.db.GetFeedByURL(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}
	params := database.DeleteFeedFollowsForUserParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.db.DeleteFeedFollowsForUser(context.Background(), params)
	if err != nil{
		return fmt.Errorf("feed could not be deleted")
	}
	return nil
}
