package bootstrap

import (
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Nginx runs in front of the binary on the same server (Cipi)...
			m.Proxies = []string{"127.0.0.1"}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if current := models.CurrentUser(r); current != nil {
		user = map[string]any{"id": current.ID, "name": current.Name, "email": current.Email}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"auth":   map[string]any{"user": user},
		"status": r.Session().Get("status"),
		"stack":  stack(),
	}, nil
}

func stack() map[string]any {
	return map[string]any{
		"name":       "Laravel Go",
		"tagline":    "This edition runs on Laravel for Go: one compiled binary, built by Cipi with go build at every deploy and switched blue/green behind Nginx.",
		"repository": "https://github.com/cipi-sh/laravel-go",
		"details": []map[string]string{
			{"label": "Framework", "value": "Laravel Go " + laravel.Version},
			{"label": "Compiler", "value": runtime.Version()},
			{"label": "Server", "value": "Native binary, blue/green"},
			{"label": "Database", "value": "MariaDB"},
		},
	}
}
