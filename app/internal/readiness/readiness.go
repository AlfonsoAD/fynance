// Package readiness tells the host whether this version can take traffic.
package readiness

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/database/migrations"
)

const path = "/ready"

// Check fails until every migration ran, so a deploy keeps the previous version online meanwhile.
// It goes before the host check because the platform calls it with a host of its own.
type Check struct{}

func (Check) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet || r.URL.Path != path {
		return next(r)
	}
	names := make([]string, len(migrations.All))
	for i, m := range migrations.All {
		names[i] = m.Name
	}
	ran, err := db.SelectOne[int64](r, `select count(distinct migration) from migrations where migration = any(?::text[])`, names)
	if err != nil || ran != int64(len(names)) {
		return web.JSON(map[string]bool{"ready": false}).WithStatus(http.StatusServiceUnavailable)
	}
	return web.JSON(map[string]bool{"ready": true})
}
