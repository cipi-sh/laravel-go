package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageListsPublishedPosts(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Live post" })
	client.Create(factories.Post.State(factories.Draft), func(p *models.Post) { p.Title = "Hidden draft" })

	client.Get("/").
		AssertOK().
		AssertInertia("blog/index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "Live post")
}

func TestAPublishedPostHasItsOwnPage(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Hello Go"
		p.Slug = "hello-go"
	})

	client.Get("/posts/hello-go").
		AssertOK().
		AssertInertia("blog/show").
		AssertProp("post.title", "Hello Go")
}

func TestDraftsAreNotPublic(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post.State(factories.Draft), func(p *models.Post) { p.Slug = "secret" })

	client.Get("/posts/secret").AssertNotFound()
}

func TestEveryPageSaysWhichStackServesIt(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertInertia("blog/index").AssertProp("stack.name", "Laravel Go")
}
