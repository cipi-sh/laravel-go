package posts

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type PostForm struct {
	Title     string  `json:"title"`
	Excerpt   *string `json:"excerpt"`
	Body      string  `json:"body"`
	Published bool    `json:"published"`
}

func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Excerpt, rule.Max(300)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	total, err := db.Table("posts").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	published, err := db.Table("posts").WhereNotNull("published_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/posts/index", inertia.Props{
		"posts": posts,
		"stats": map[string]any{
			"total":     total,
			"published": published,
			"drafts":    total - published,
		},
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("admin/posts/create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	slug, err := actions.UniqueSlug(r, form.Title)
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{
		UserID:  models.CurrentUser(r).ID,
		Title:   form.Title,
		Slug:    slug,
		Excerpt: form.Excerpt,
		Body:    form.Body,
	}

	if form.Published {
		now := date.Now(r)
		post.PublishedAt = &now
	}

	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/posts").With("status", "Post created.")
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/posts/edit", inertia.Props{"post": post})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post.Title = form.Title
	post.Excerpt = form.Excerpt
	post.Body = form.Body

	switch {
	case !form.Published:
		post.PublishedAt = nil
	case post.PublishedAt == nil:
		now := date.Now(r)
		post.PublishedAt = &now
	}

	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/posts").With("status", "Post saved.")
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/posts").With("status", "Post deleted.")
}
