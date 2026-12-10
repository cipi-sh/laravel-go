package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/posts").AssertRedirect("/login")
}

func TestTheDemoAccountCanSignIn(t *testing.T) {
	client := tests.New(t)

	client.Seed("database").
		Post("/login", url.Values{"email": {seeders.DemoEmail}, "password": {seeders.DemoPassword}}).
		AssertRedirect("/admin/posts").
		AssertAuthenticated()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)

	client.Seed("database").
		From("/login").
		Post("/login", url.Values{"email": {seeders.DemoEmail}, "password": {"nope"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestTheDashboardCountsPosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Post)
	client.Create(factories.Post.State(factories.Draft))

	client.ActingAs(&user).Get("/admin/posts").
		AssertOK().
		AssertInertia("admin/posts/index").
		AssertProp("stats.total", 2).
		AssertProp("stats.published", 1).
		AssertProp("stats.drafts", 1)
}

func TestAPostCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/admin/posts", map[string]any{"title": "Hello Go", "excerpt": nil, "body": "Body.", "published": true}).
		AssertRedirect("/admin/posts")

	client.AssertDatabaseHas("posts", db.Values{"slug": "hello-go", "user_id": user.ID})
}

func TestSlugsStayUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Post, func(p *models.Post) { p.Slug = "same-title" })

	client.ActingAs(&user).
		PostJSON("/admin/posts", map[string]any{"title": "Same title", "body": "Body.", "published": false}).
		AssertRedirect("/admin/posts")

	client.AssertDatabaseHas("posts", db.Values{"slug": "same-title-2"})
}

func TestAPostNeedsATitleAndABody(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/admin/posts/create").
		Post("/admin/posts", url.Values{"title": {""}, "body": {""}}).
		AssertRedirectBackWithErrors("title", "body")
}

func TestUnpublishingTurnsAPostIntoADraft(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post)

	client.ActingAs(&user).
		PutJSON(fmt.Sprintf("/admin/posts/%d", post.ID), map[string]any{"title": "Renamed", "body": "New body.", "published": false}).
		AssertRedirect("/admin/posts")

	updated, err := model.Find[models.Post](client.Context(), post.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Title != "Renamed" || updated.PublishedAt != nil {
		t.Errorf("expected a renamed draft, got %q published at %v", updated.Title, updated.PublishedAt)
	}
}

func TestAPostCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post)

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/admin/posts/%d", post.ID)).
		AssertRedirect("/admin/posts")

	client.AssertModelMissing(&post)
}
