package routes

import (
	"ainyx.com/internal/handler"
	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, h *handler.Handler) {
	api := app.Group("/api")
	api.Get("/users", h.List)
	api.Get("/users/:id", h.Get)
	api.Post("/users", h.Create)
	api.Put("/users/:id", h.Update)
	api.Delete("/users/:id", h.Delete)
}
