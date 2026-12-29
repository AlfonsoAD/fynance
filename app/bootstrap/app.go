package bootstrap

import (
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/internal/readiness"
	"app/internal/reminders"
	"app/internal/security"
	"app/internal/workspaces"
	"app/jobs"
	"app/lang"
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
			if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
				m.Proxies = strings.Split(proxies, ",")
			}
			m.Global.Prepend(readiness.Check{})
			m.Web.Append(security.Headers{Strict: cfg.App.Env == "production"})
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:        resources.Views,
		Translations: lang.Files,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		// The server sends the reminders itself, so hosting needs no separate scheduler.
		Ticks: []laravel.Tick{{
			Name: "daily-reminders", Every: 5 * time.Minute, Jitter: 30 * time.Second, Immediately: true,
			When: func(host laravel.Host) bool { return host.IsServer() },
			Run:  reminders.Daily,
		}},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{"name": config.From(r).App.Name, "status": r.Session().Get("status"), "user": nil, "workspaces": nil}
	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}
	list, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return nil, err
	}
	props["user"] = map[string]any{"id": user.ID, "name": user.Name, "personalColor": user.PersonalColor, "familyColor": user.FamilyColor}
	props["workspaces"] = list
	return props, nil
}
