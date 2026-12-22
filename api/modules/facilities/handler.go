package facilities

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gitlab.com/Norvet/nvterr"
	"gitlab.com/Norvet/nvtlog"
	"gitlab.com/Norvet/nvtval"
)

type handler struct {
	service *service
}

func newHandler(service *service) *handler {
	return &handler{service: service}
}

func (h *handler) search(ctx fiber.Ctx) error {
	var req searchQuery
	if err := ctx.Bind().Query(&req); err != nil {
		nerr := nvterr.ErrBadRequest
		return nvtlog.Response(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	if errs := nvtval.SanitizeAndValidate(&req); len(errs) > 0 {
		return nvtlog.Response(ctx, nvterr.ErrValidationFailed, fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	response, err := h.service.search(&req)
	if err != nil {
		nerr := nvterr.From(err)
		return nvtlog.ErrorResponse(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (h *handler) nearby(ctx fiber.Ctx) error {
	var req nearbyQuery
	if err := ctx.Bind().Query(&req); err != nil {
		nerr := nvterr.ErrBadRequest
		return nvtlog.Response(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	if errs := nvtval.SanitizeAndValidate(&req); len(errs) > 0 {
		return nvtlog.Response(ctx, nvterr.ErrValidationFailed, fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	response, err := h.service.nearby(&req)
	if err != nil {
		nerr := nvterr.From(err)
		return nvtlog.ErrorResponse(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (h *handler) detail(ctx fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 64)
	if err != nil || id == 0 {
		nerr := nvterr.ErrBadRequest
		return nvtlog.Response(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	response, err := h.service.detail(uint(id))
	if err != nil {
		nerr := nvterr.From(err)
		return nvtlog.ErrorResponse(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}