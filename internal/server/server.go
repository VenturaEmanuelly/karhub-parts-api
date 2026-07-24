package server

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/timeout"
)

type server struct {
	handler    Handler
	serverPort string
	timeout    time.Duration
}

func (s *server) handlers(app *fiber.App) {
	app.Post("/parts/create", timeout.NewWithContext(s.handler.Post, s.timeout))
	app.Get("/parts/list", timeout.NewWithContext(s.handler.List, s.timeout))
	app.Get("/parts/category", timeout.NewWithContext(s.handler.GetByCategory, s.timeout))
	app.Get("/parts/restock/priorities", timeout.NewWithContext(s.handler.RestockPriority, s.timeout))
	app.Put("/parts/update", timeout.NewWithContext(s.handler.Update, s.timeout))
	app.Delete("/parts/delete/:id", timeout.NewWithContext(s.handler.Delete, s.timeout))

}

func (s *server) Start() {
	app := fiber.New(fiber.Config{
		ReadTimeout:  s.timeout,
		WriteTimeout: s.timeout,
		IdleTimeout:  s.timeout,
	})

	s.handlers(app)
	log.Fatal(app.Listen(":" + s.serverPort))
}

func NewServer(handler Handler, serverPort string, timeout time.Duration) *server {
	return &server{handler: handler, serverPort: serverPort, timeout: timeout}
}
