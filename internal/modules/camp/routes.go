package camp

import "github.com/gofiber/fiber/v3"

func (api *API) Register(user, admin fiber.Router) {
	user.Get("/special-activities", api.handle(special))
	user.Get("/special-activities/:id", api.handle(special))
	user.Post("/special-activities/:id/submissions", api.handle(submit))
	user.Get("/evidence/:id", api.handle(image))
	user.Get("/staff/special-activities", api.handle(special))
	user.Post("/staff/special-activities", api.handle(changeSpecial))
	user.Patch("/staff/special-activities/:id", api.handle(changeSpecial))
	user.Post("/staff/special-activities/:id/open", api.handle(changeSpecial))
	user.Post("/staff/special-activities/:id/close", api.handle(changeSpecial))
	admin.Get("/special-activities", api.handle(special))
	admin.Patch("/special-activities/:id", api.handle(changeSpecial))
	admin.Delete("/special-activities/:id", api.handle(changeSpecial))
	admin.Post("/special-activities/:id/extend", api.handle(changeSpecial))
	admin.Get("/submissions", api.handle(submissions))
	admin.Get("/submissions/:id", api.handle(submissions))
	admin.Post("/submissions/:id/approve", api.handle(review))
	admin.Post("/submissions/:id/reject", api.handle(review))
	admin.Post("/submissions/:id/allow-resubmit", api.handle(review))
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
