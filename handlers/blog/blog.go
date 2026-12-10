package blog

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		WhereNotNull("published_at").
		OrderByDesc("published_at").
		OrderByDesc("id").
		Paginate(r, r.Page(9))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("blog/index", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if !post.IsPublished() {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("blog/show", inertia.Props{"post": post})
}
