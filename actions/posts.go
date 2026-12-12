package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

// UniqueSlug turns a title into a slug no other post has yet: "hello-world", then "hello-world-2"...
func UniqueSlug(ctx context.Context, title string) (string, error) {
	base := str.Slug(str.ASCII(title))
	if base == "" {
		base = "post"
	}

	slug := base

	for suffix := 2; ; suffix++ {
		taken, err := db.Table("posts").WhereEq("slug", slug).Count(ctx)
		if err != nil {
			return "", fmt.Errorf("checking slug %q: %w", slug, err)
		}

		if taken == 0 {
			return slug, nil
		}

		slug = fmt.Sprintf("%s-%d", base, suffix)
	}
}
