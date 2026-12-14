package camp

import "github.com/gofiber/fiber/v3"

func (api *API) Register(user, admin fiber.Router) {
	user.Get("/groups/me", api.handle(myGroup))
	user.Get("/groups/me/members/:userId", api.handle(member))
	user.Get("/scoreboard", api.handle(scoreboard))
	user.Get("/announcements", api.handle(announcements))
	user.Get("/me", api.handle(me))
	user.Post("/link/preview", api.handle(link))
	user.Post("/link/confirm", api.handle(link))
	admin.Get("/imports/template", api.handle(template))
	admin.Post("/imports/preview", api.handle(preview))
	admin.Post("/imports/:id/commit", api.handle(commitImport))
}
