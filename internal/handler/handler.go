package handler

import (
	"fmt"
	entity "karhub/internal/usecase/part"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
)

type partsHandler struct {
	usecase PartsUsecase
}

func (h *partsHandler) Post(ctx *fiber.Ctx) error {
	var part entity.Part

	err := ctx.BodyParser(&part)
	if err != nil {
		log.Error(fmt.Sprintf("error to unmarshal: %s", err))
		return err
	}

	part, err = h.usecase.Create(ctx.UserContext(), part)
	if err != nil {
		log.Error(fmt.Sprintf("error to post create: %s", err))
		return err
	}

	return ctx.Status(200).JSON(part)
}

func (h *partsHandler) List(ctx *fiber.Ctx) error {

	start := time.Now()
	fmt.Printf("[HANDLER] Recebeu a requisição /parts/list...\n")

	parts, err := h.usecase.List(ctx.UserContext())

	fmt.Printf("[HANDLER] Usecase retornou em: %v\n", time.Since(start))

	if err != nil {
		log.Error(fmt.Sprintf("error to get list : %s", err))
		return err
	}

	return ctx.Status(200).JSON(parts)

}

func (h *partsHandler) GetByCategory(ctx *fiber.Ctx) error {
	category := ctx.Query("category")

	part, err := h.usecase.ReadByCategory(ctx.UserContext(), category)
	if err != nil {
		log.Error(fmt.Sprintf("error to read : %s", err))
		return err
	}

	return ctx.Status(200).JSON(part)
}

func (h *partsHandler) Update(ctx *fiber.Ctx) error {
	var part entity.Part

	err := ctx.BodyParser(&part)
	if err != nil {
		log.Error(fmt.Sprintf("error to unmarshal: %s", err))
		return err
	}

	parts, err := h.usecase.Update(ctx.UserContext(), part)
	if err != nil {
		log.Error(fmt.Sprintf("error to update: %s", err))
		return err
	}

	return ctx.Status(200).JSON(parts)
}

func (h *partsHandler) Delete(ctx *fiber.Ctx) error {
	idFromParam := ctx.Params("id")

	id, err := uuid.Parse(idFromParam)
	if err != nil {
		log.Error(fmt.Sprintf("error to parse: %s", err))
		return err
	}
	err = h.usecase.Delete(ctx.UserContext(), id)
	if err != nil {
		log.Error(fmt.Sprintf("error to delete: %s", err))
		return err
	}

	ctx.Status(200)
	return nil
}

func (h *partsHandler) RestockPriority(ctx *fiber.Ctx) error {
	priorities, err := h.usecase.RestockPriority(ctx.UserContext())
	if err != nil {
		log.Error(fmt.Sprintf("error to get restock_priority : %s", err))
		return err
	}

	return ctx.Status(200).JSON(priorities)
}

func NewHandler(usecase PartsUsecase) *partsHandler {
	return &partsHandler{usecase: usecase}
}
