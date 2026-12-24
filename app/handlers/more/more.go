package more

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/internal/workspaces"
)

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("More", inertia.Props{"workspace": w})
}
