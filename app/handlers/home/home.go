package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{"name": models.CurrentUser(r).Name})
}
