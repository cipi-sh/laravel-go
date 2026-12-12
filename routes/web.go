package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/blog"
	"app/handlers/posts"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", blog.Index).Name("blog.index")
	route.Get("/posts/{post:slug}", blog.Show).Name("blog.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Get("/admin", func(*web.Request) *web.Response {
			return web.Redirect("/admin/posts")
		})
		route.Get("/admin/posts", posts.Index).Name("dashboard")
		route.Get("/admin/posts/create", posts.Create)
		route.Post("/admin/posts", posts.Store)
		route.Get("/admin/posts/{post}/edit", posts.Edit)
		route.Put("/admin/posts/{post}", posts.Update)
		route.Delete("/admin/posts/{post}", posts.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
