package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand"

	"github.com/anandhansreekumar/go-social/internal/store"
)

var usernames = []string{
	"alice", "bob", "charlie", "david", "emma",
	"frank", "grace", "henry", "isabella", "jack",
	"karen", "liam", "mia", "noah", "olivia",
	"peter", "quinn", "rachel", "samuel", "tina",
	"uma", "victor", "wendy", "xavier", "yara",
	"zane", "aaron", "bella", "carlos", "diana",
	"ethan", "fiona", "george", "hannah", "ian",
	"julia", "kevin", "laura", "mason", "nina",
	"oscar", "paula", "ryan", "sophia", "tyler",
	"ursula", "vince", "willow", "yusuf", "zoe",
}

var titles = []string{
	"Morning Routines",
	"Why I Started Running",
	"Weekend Trip Ideas",
	"Simple Pasta Recipe",
	"Books I Loved This Year",
	"Remote Work Tips",
	"Learning to Cook",
	"Budgeting Basics",
	"A Walk in the Rain",
	"Coffee Around the World",
	"Minimalism at Home",
	"My Photography Journey",
	"Tips for Better Sleep",
	"Gardening for Beginners",
	"Movies Worth Rewatching",
	"Staying Focused",
	"Travel on a Budget",
	"Small Habits, Big Change",
	"Favorite Podcasts",
	"Lessons from Failure",
}

var contents = []string{
	"Starting the day with a short routine can make everything that follows feel calmer.",
	"I never thought I'd enjoy running, but a few weeks in, it became the best part of my day.",
	"Looking for a quick getaway? Here are a few places that are worth the short trip.",
	"All you need is garlic, olive oil, and good pasta for a dinner ready in twenty minutes.",
	"These are the books that stuck with me long after I turned the last page.",
	"Working from home takes discipline. A dedicated space and clear boundaries help a lot.",
	"Cooking is less about recipes and more about learning to taste and adjust as you go.",
	"Track what you spend for one month. The patterns you find might surprise you.",
	"There's something peaceful about walking in light rain with nowhere to be.",
	"From strong espresso to slow-brewed pour-over, every culture has its own way to enjoy coffee.",
	"Owning less doesn't mean having less. It means making room for what matters.",
	"A camera taught me to slow down and notice the small details around me.",
	"Consistent bedtimes, less screen time, and a cool room can transform how you rest.",
	"Start with herbs. They're forgiving, useful, and a great way to build confidence.",
	"Some films get better every time you watch them. Here are a few of my favorites.",
	"Turn off notifications, pick one task, and give it your full attention for twenty-five minutes.",
	"Traveling cheaply is about planning ahead, staying flexible, and eating where locals eat.",
	"Tiny daily improvements add up faster than you'd think. Start with just five minutes.",
	"A good podcast turns a long commute or a boring chore into something to look forward to.",
	"Every mistake I made taught me something I couldn't have learned any other way.",
}

var tags = []string{
	"lifestyle",
	"travel",
	"food",
	"fitness",
	"books",
	"productivity",
	"cooking",
	"finance",
	"nature",
	"coffee",
	"minimalism",
	"photography",
	"health",
	"gardening",
	"movies",
	"focus",
	"budget",
	"habits",
	"podcasts",
	"growth",
}

var comments = []string{
	"Great read, thanks for sharing!",
	"I completely agree with this.",
	"This was really helpful, bookmarking it.",
	"Never thought about it this way before.",
	"Love the simple explanation.",
	"Can you write more on this topic?",
	"Just tried this and it worked perfectly.",
	"Such a nice perspective, thank you.",
	"This made my day a little better.",
	"Well written and easy to follow.",
}

func Seed(store store.Storage, db *sql.DB) {
	ctx := context.Background()

	users := generateUsers(100)
	tx, _ := db.BeginTx(ctx, nil)

	for _, user := range users {
		err := store.Users.Create(ctx, tx, user)
		if err != nil {
			_ = tx.Rollback()
			log.Println("Error creating user:", err)
			return
		}
	}

	tx.Commit()

	posts := generatePosts(200, users)
	for _, post := range posts {
		err := store.Posts.Create(ctx, post)
		if err != nil {
			log.Println("Error creating post:", err)
			return
		}
	}

	comments := generateComments(500, users, posts)
	for _, comment := range comments {
		err := store.Comments.Create(ctx, comment)
		if err != nil {
			log.Println("Error creating comment:", err)
			return
		}
	}

	log.Println("Seeding completed successfully")
}

func generateUsers(count int) []*store.User {
	users := make([]*store.User, count)

	for i := 0; i < count; i++ {
		users[i] = &store.User{
			Username: usernames[i%len(usernames)] + fmt.Sprintf("%d", i),
			Email:    usernames[i%len(usernames)] + fmt.Sprintf("%d", i) + "@example.com",
		}
	}

	return users
}

func generatePosts(count int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, count)

	for i := 0; i < count; i++ {
		user := users[rand.Intn(len(users))]

		posts[i] = &store.Post{
			UserID:  user.ID,
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			Tags: []string{
				titles[rand.Intn(len(titles))],
				titles[rand.Intn(len(titles))],
			},
		}
	}

	return posts
}

func generateComments(count int, users []*store.User, posts []*store.Post) []*store.Comment {
	result := make([]*store.Comment, count)

	for i := 0; i < count; i++ {
		result[i] = &store.Comment{
			PostID:  posts[rand.Intn(len(posts))].ID,
			UserID:  users[rand.Intn(len(users))].ID,
			Content: comments[rand.Intn(len(comments))],
		}
	}

	return result
}
