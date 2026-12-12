package commands

import (
	"context"
	"flag"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

// UserPassword sets a new password for an admin user.
type UserPassword struct {
	password string
}

func (*UserPassword) Name() string        { return "user:password" }
func (*UserPassword) Description() string { return "Set a new password for an admin user" }

func (u *UserPassword) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.password, "password", "", "The new password (without it, the command asks for it and keeps it out of the shell history)")
}

func (*UserPassword) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "email", Description: "The email address the user signs in with", Required: true},
	}
}

func (u *UserPassword) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(c.Args[0])

	found, err := db.Table("users").WhereEq("email", email).Count(ctx)
	if err != nil {
		return err
	}

	if found == 0 {
		c.Error("No user signs in with " + email + ".")

		return nil
	}

	password := u.password
	if password == "" {
		password, err = c.Secret(ctx, "New password", console.Required())
		if err != nil {
			return err
		}
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	if _, err := db.Table("users").WhereEq("email", email).Update(ctx, db.Values{
		"password":   hashed,
		"updated_at": date.Now(ctx),
	}); err != nil {
		return err
	}

	c.Successf("Password of %s updated.", email)

	return nil
}
