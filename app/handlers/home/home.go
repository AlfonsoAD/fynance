package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/workspaces"
)

func Index(r *web.Request) *web.Response {
	w, err := workspaces.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/w/" + w.ID.String())
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"workspace": w, "accounts": list, "available": accounts.Available(list)}
	if w.IsFamily() {
		members, err := workspaces.Members(r, w.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["members"] = members
	}
	return inertia.Render("Home", props)
}
