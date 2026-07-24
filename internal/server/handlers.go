package server

import "github.com/gofiber/fiber/v2"

type Handler interface {
	Post(ctx *fiber.Ctx) error
	List(ctx *fiber.Ctx) error
	GetByCategory(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
	RestockPriority(ctx *fiber.Ctx) error
}
