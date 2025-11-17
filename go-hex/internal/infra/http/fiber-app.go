package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sideDesert/go-hex/internal/config"
)

type FiberApp struct {
	app  *fiber.App
	addr string
}

func NewFiberApp(cfg *config.Config) *FiberApp {
	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
	})
	port := cfg.HTTP.Port
	host := cfg.HTTP.Host

	addr := host + ":" + port

	return &FiberApp{
		addr: addr,
		app:  app,
	}
}

func (fb *FiberApp) Listen(addr string) error {
	return fb.app.Listen(addr)
}

func (fb *FiberApp) Shutdown() error {
	return fb.app.Shutdown()
}

func (fb *FiberApp) App() *fiber.App {
	return fb.app
}
