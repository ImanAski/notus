package handlers

import (
	"github.com/gofiber/fiber/v3"
	"notus/service"
)

type TagHandler struct {
	tagService service.TagService
}

func NewTagHandler(tagService service.TagService) *TagHandler {
	return &TagHandler{tagService: tagService}
}

func (h *TagHandler) ListNotes(c *fiber.Ctx) error {
	return nil
}
