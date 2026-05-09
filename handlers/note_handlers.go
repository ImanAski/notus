package handlers

import (
	"github.com/gofiber/fiber/v3"
	"net/http"
	"notus/service"
)

type NoteHandler struct {
	noteService service.NoteService
}

func NewNoteHandler(ns service.NoteService) *NoteHandler {
	return &NoteHandler{
		noteService: ns,
	}
}

func (nh *NoteHandler) GetNote(c fiber.Ctx) error {
	id := c.Params("id")

	note, err := nh.noteService.FindNote(c.Context(), id)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(note)
}

func (nh *NoteHandler) SearchNotes(c fiber.Ctx) error {
	text := c.Query("q")

	notes, err := nh.noteService.SearchVector(c.Context(), text, 10)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(notes)
}

func (nh *NoteHandler) ListNotes(c fiber.Ctx) error {
	//limit, err := strconv.ParseInt(c.Query("limit"), 10, 1)
	//if err != nil {
	//	return err
	//}
	//offset, err := strconv.ParseInt(c.Query("offset"), 10, 1)
	//if err != nil {
	//	return err
	//}

	notes, err := nh.noteService.ListNotes(c.Context(), int(10), int(0))
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(notes)
}

func (nh *NoteHandler) CreateNote(c fiber.Ctx) error {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	note, err := nh.noteService.CreateNote(c.Context(), req.Title, req.Content)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(note)
}

func (nh *NoteHandler) DeleteNote(c fiber.Ctx) error {
	id := c.Params("id")

	if err := nh.noteService.DeleteNote(c.Context(), id); err != nil {
		return err
	}

	return c.SendStatus(http.StatusOK)
}
