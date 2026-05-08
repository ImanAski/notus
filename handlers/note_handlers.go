package handlers

import (
	"net/http"
	"notus/service"

	"github.com/gofiber/fiber/v3"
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

// TODO: implement me
func (nh *NoteHandler) ListNotes(c fiber.Ctx) error {
	var notes []string
	notes = append(notes, "helloc")
	notes = append(notes, "helloc")
	notes = append(notes, "helloc")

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
