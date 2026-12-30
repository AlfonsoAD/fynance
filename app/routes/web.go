package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/agreements"
	"app/handlers/assignments"
	"app/handlers/authenticators"
	"app/handlers/bills"
	"app/handlers/budgets"
	"app/handlers/cards"
	"app/handlers/categories"
	"app/handlers/challenges"
	"app/handlers/chores"
	"app/handlers/contributions"
	"app/handlers/debtpayments"
	"app/handlers/debts"
	"app/handlers/devices"
	"app/handlers/exports"
	"app/handlers/goals"
	"app/handlers/home"
	"app/handlers/households"
	"app/handlers/invitations"
	"app/handlers/members"
	"app/handlers/more"
	"app/handlers/movements"
	"app/handlers/notifications"
	"app/handlers/passwords"
	"app/handlers/plan"
	"app/handlers/profile"
	"app/handlers/reconciliations"
	"app/handlers/recoverycodes"
	"app/handlers/reservations"
	"app/handlers/sessions"
	"app/handlers/testnotifications"
	"app/handlers/turns"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/two-factor", challenges.Create)
		route.Post("/two-factor", challenges.Store)
		route.Get("/forgot-password", passwords.Forgot)
		route.Post("/forgot-password", passwords.SendLink)
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Reset)
	})

	route.Get("/invitations/{token}", invitations.Show)
	route.Post("/invitations/{token}", invitations.Store)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Index).Name("home")
		route.Post("/logout", sessions.Destroy)

		route.Get("/profile", profile.Show)
		route.Put("/profile/colors", profile.UpdateColors)
		route.Put("/profile/password", passwords.Update)
		route.Get("/profile/two-factor", authenticators.Show)
		route.Post("/profile/two-factor", authenticators.Store)
		route.Put("/profile/two-factor", authenticators.Update)
		route.Delete("/profile/two-factor", authenticators.Destroy)
		route.Post("/profile/recovery-codes", recoverycodes.Store)
		route.Get("/profile/notifications", notifications.Show)
		route.Put("/profile/notifications", notifications.Update)
		route.Post("/profile/notifications/test", testnotifications.Store)
		route.Post("/profile/devices", devices.Store)
		route.Delete("/profile/devices", devices.Destroy)
		route.Get("/household/create", households.Create)
		route.Post("/household", households.Store)

		route.Get("/w/{workspace}", home.Show)
		route.Get("/w/{workspace}/plan", plan.Show)
		route.Get("/w/{workspace}/more", more.Show)

		route.Get("/w/{workspace}/history", movements.Index)
		route.Get("/w/{workspace}/movements/create", movements.Create)
		route.Post("/w/{workspace}/movements", movements.Store)
		route.Get("/w/{workspace}/movements/{movement}", movements.Show)
		route.Get("/w/{workspace}/movements/{movement}/edit", movements.Edit)
		route.Put("/w/{workspace}/movements/{movement}", movements.Update)
		route.Post("/w/{workspace}/movements/{movement}/cancel", movements.Cancel)

		route.Get("/w/{workspace}/budget", budgets.Show)
		route.Put("/w/{workspace}/budget", budgets.Update)

		route.Get("/w/{workspace}/goals", goals.Index)
		route.Get("/w/{workspace}/goals/create", goals.Create)
		route.Post("/w/{workspace}/goals", goals.Store)
		route.Get("/w/{workspace}/goals/{goal}", goals.Show)
		route.Get("/w/{workspace}/goals/{goal}/edit", goals.Edit)
		route.Put("/w/{workspace}/goals/{goal}", goals.Update)
		route.Delete("/w/{workspace}/goals/{goal}", goals.Destroy)
		route.Get("/w/{workspace}/goals/{goal}/reservations/create", reservations.Create)
		route.Post("/w/{workspace}/goals/{goal}/reservations", reservations.Store)

		route.Get("/w/{workspace}/debts", debts.Index)
		route.Get("/w/{workspace}/debts/create", debts.Create)
		route.Post("/w/{workspace}/debts", debts.Store)
		route.Get("/w/{workspace}/debts/{debt}", debts.Show)
		route.Get("/w/{workspace}/debts/{debt}/edit", debts.Edit)
		route.Put("/w/{workspace}/debts/{debt}", debts.Update)
		route.Delete("/w/{workspace}/debts/{debt}", debts.Destroy)
		route.Get("/w/{workspace}/debts/{debt}/payments/create", debtpayments.Create)
		route.Post("/w/{workspace}/debts/{debt}/payments", debtpayments.Store)
		route.Get("/w/{workspace}/debts/{debt}/payments/{payment}/edit", debtpayments.Edit)
		route.Put("/w/{workspace}/debts/{debt}/payments/{payment}", debtpayments.Update)
		route.Delete("/w/{workspace}/debts/{debt}/payments/{payment}", debtpayments.Destroy)

		route.Get("/w/{workspace}/accounts", accounts.Index)
		route.Post("/w/{workspace}/accounts", accounts.Store)
		route.Put("/w/{workspace}/accounts/{account}", accounts.Update)
		route.Delete("/w/{workspace}/accounts/{account}", accounts.Destroy)

		route.Get("/w/{workspace}/cards/{card}", cards.Show)
		route.Put("/w/{workspace}/cards/{card}", cards.Update)
		route.Post("/w/{workspace}/cards/{card}/statement", cards.ConfirmStatement)

		route.Get("/w/{workspace}/categories", categories.Index)
		route.Post("/w/{workspace}/categories", categories.Store)
		route.Put("/w/{workspace}/categories/{category}", categories.Update)
		route.Delete("/w/{workspace}/categories/{category}", categories.Destroy)

		route.Get("/w/{workspace}/bills", bills.Index)
		route.Get("/w/{workspace}/bills/create", bills.Create)
		route.Post("/w/{workspace}/bills", bills.Store)
		route.Get("/w/{workspace}/bills/{schedule}/edit", bills.Edit)
		route.Put("/w/{workspace}/bills/{schedule}", bills.Update)
		route.Delete("/w/{workspace}/bills/{schedule}", bills.Destroy)
		route.Get("/w/{workspace}/due/{occurrence}", bills.Show)
		route.Post("/w/{workspace}/due/{occurrence}/pay", bills.Pay)
		route.Post("/w/{workspace}/due/{occurrence}/link", bills.Link)
		route.Post("/w/{workspace}/due/{occurrence}/skip", bills.Skip)
		route.Post("/w/{workspace}/due/{occurrence}/payments/{payment}/unlink", bills.Unlink)

		route.Get("/w/{workspace}/accounts/{account}/check", reconciliations.Show)
		route.Post("/w/{workspace}/accounts/{account}/check", reconciliations.Store)

		route.Get("/w/{workspace}/export", exports.Show)
		route.Get("/w/{workspace}/export/movements.csv", exports.Download)

		route.Get("/w/{workspace}/contributions", contributions.Index)
		route.Get("/w/{workspace}/contributions/create", contributions.Create)
		route.Post("/w/{workspace}/contributions", contributions.Store)
		route.Post("/w/{workspace}/contributions/{contribution}/cancel", contributions.Cancel)
		route.Get("/w/{workspace}/agreement", agreements.Edit)
		route.Put("/w/{workspace}/agreement", agreements.Update)
		route.Delete("/w/{workspace}/agreement", agreements.Destroy)

		route.Get("/w/{workspace}/chores", chores.Index)
		route.Get("/w/{workspace}/chores/create", chores.Create)
		route.Post("/w/{workspace}/chores", chores.Store)
		route.Get("/w/{workspace}/chores/{chore}/edit", chores.Edit)
		route.Put("/w/{workspace}/chores/{chore}", chores.Update)
		route.Delete("/w/{workspace}/chores/{chore}", chores.Destroy)
		route.Get("/w/{workspace}/turns/{turn}", turns.Show)
		route.Put("/w/{workspace}/turns/{turn}", turns.Update)
		route.Post("/w/{workspace}/turns/{turn}/assignment", assignments.Store)
		route.Put("/w/{workspace}/turns/{turn}/assignment", assignments.Update)
		route.Delete("/w/{workspace}/turns/{turn}/assignment", assignments.Destroy)

		route.Get("/w/{workspace}/members", members.Index)
		route.Delete("/w/{workspace}/members/{member}", members.Destroy)
		route.Post("/w/{workspace}/invitations", members.Invite)
		route.Delete("/w/{workspace}/invitations/{invitation}", members.RevokeInvitation)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
