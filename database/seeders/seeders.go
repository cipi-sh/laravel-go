package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const (
	DemoEmail    = "demo@cipi.sh"
	DemoPassword = "Demo[123]@_CiPi!!!"
)

// The demo posts, the same in every edition of the blog...
//
//go:embed posts.json
var demoPosts []byte

type demoPost struct {
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Excerpt   string `json:"excerpt"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
	DaysAgo   int    `json:"days_ago"`
}

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	user, err := demoUser(ctx)
	if err != nil {
		return err
	}

	var posts []demoPost
	if err := json.Unmarshal(demoPosts, &posts); err != nil {
		return fmt.Errorf("reading the demo posts: %w", err)
	}

	now := date.Now(ctx)

	for _, post := range posts {
		var publishedAt any
		if post.Published {
			publishedAt = now.AddDate(0, 0, -post.DaysAgo)
		}

		err := db.Table("posts").UpdateOrInsert(ctx,
			db.Values{"slug": post.Slug},
			db.Values{
				"user_id":      user.ID,
				"title":        post.Title,
				"excerpt":      post.Excerpt,
				"body":         post.Body,
				"published_at": publishedAt,
				"created_at":   now,
				"updated_at":   now,
			},
		)
		if err != nil {
			return fmt.Errorf("seeding %q: %w", post.Slug, err)
		}
	}

	return nil
}

// demoUser finds the demo account, or creates it: running the seeder again keeps a password you changed...
func demoUser(ctx context.Context) (models.User, error) {
	exists, err := db.Table("users").WhereEq("email", DemoEmail).Count(ctx)
	if err != nil {
		return models.User{}, err
	}

	if exists == 0 {
		hashed, err := hash.Make(ctx, DemoPassword)
		if err != nil {
			return models.User{}, err
		}

		now := date.Now(ctx)
		user := models.User{Name: "Cipi Demo", Email: DemoEmail, Password: hashed, EmailVerifiedAt: &now}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, fmt.Errorf("creating the demo user: %w", err)
		}

		return user, nil
	}

	return model.Query[models.User]().WhereEq("email", DemoEmail).First(ctx)
}
