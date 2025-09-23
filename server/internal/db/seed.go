package db

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/ThembaniFubesi/social/internal/store"
)

var usernames = []string{
	"alice", "bob", "charlie", "dave", "eve",
	"frank", "grace", "heidi", "ivan", "judy",
	"mallory", "niaj", "oscar", "peggy", "quinn",
	"rudy", "sybil", "trent", "ursula", "victor",
	"wendy", "xander", "yvonne", "zack",
}

var titles = []string{
	"Hello World", "My First Post", "A Day in the Life",
	"Learning Go", "Database Seeding", "Random Thoughts",
	"Tech Trends", "Travel Diaries", "Food Adventures",
	"Book Reviews", "Movie Nights", "Music Vibes",
}

var contents = []string{
	"This is a sample post content.",
	"Exploring the world of Go programming.",
	"Sharing my thoughts on recent tech trends.",
	"Traveling to new places and experiencing cultures.",
	"Delicious recipes and food reviews.",
	"Books that changed my perspective.",
	"Movies that left a lasting impression.",
	"Music that moves the soul.",
}

var tags = []string{
	"tech", "travel", "food", "books", "movies", "music", "life", "go", "programming",
}

var comments = []string{
	"Great post!", "Very informative.", "I enjoyed reading this.",
	"Thanks for sharing!", "Interesting perspective.",
	"Looking forward to more posts like this.",
	"Well written and engaging.", "I learned something new today.",
}

// Seed populates the database with initial data for users and posts.

func Seed(store store.Storage) {
	ctx := context.Background()

	users := generateUsers(100)

	for _, user := range users {
		if err := store.Users.Create(ctx, user); err != nil {
			log.Println("Error creating user:", err)
			return
		}
	}

	posts := generatePosts(users, 300)

	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Println("Error creating post:", err)
			return
		}
	}

	comments := generateComments(posts, users, 500)

	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Println("Error creating comment:", err)
			return
		}
	}

	log.Printf("Seeded %d users and %d posts and %d comments \n", len(users), len(posts), len(comments))
}

func generateUsers(num int) []*store.User {
	users := make([]*store.User, num)

	for i := 0; i < num; i++ {
		username := usernames[i%len(usernames)] + fmt.Sprintf("%d", i)
		users[i] = &store.User{
			Username: username,
			Email:    username + "@example.com",
			Password: "password",
		}
	}

	return users
}

func generatePosts(users []*store.User, num int) []*store.Post {
	posts := make([]*store.Post, num)

	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		posts[i] = &store.Post{
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			UserID:  user.ID,
			Tags:    []string{tags[rand.Intn(len(tags))], tags[rand.Intn(len(tags))]},
		}
	}

	return posts
}

func generateComments(posts []*store.Post, users []*store.User, num int) []*store.Comment {
	_comments := make([]*store.Comment, num)

	for i := 0; i < num; i++ {
		post := posts[rand.Intn(len(posts))]
		user := users[rand.Intn(len(users))]
		_comments[i] = &store.Comment{
			Content: comments[rand.Intn(len(comments))],
			PostID:  post.ID,
			UserID:  user.ID,
		}
	}

	return _comments
}
