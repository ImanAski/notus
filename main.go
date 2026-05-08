package main

import (
	"log"
	"notus/handlers"
	"notus/repo"
	"notus/service"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("notes.db"), &gorm.Config{})
	if err != nil {
		log.Fatalln(err)
	}

	// db.Exec("CREATE EXTENSION IF NOT EXISTS vector")
	err = db.AutoMigrate(&repo.Note{}, &repo.Tag{})
	if err != nil {
		log.Fatalln(err)
	}

	noteRepo := repo.NewUserRepo(db)
	noteService := service.NewNoteService(noteRepo)
	noteHandler := handlers.NewNoteHandler(noteService)

	app := fiber.New(fiber.Config{})

	api := app.Group("/api/v1")

	notes := api.Group("/notes")
	notes.Get("/:id", noteHandler.GetNote)
	notes.Get("/", noteHandler.ListNotes)
	notes.Post("", noteHandler.CreateNote)
	notes.Delete("/:id", noteHandler.DeleteNote)

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Listen(":3000")
}
