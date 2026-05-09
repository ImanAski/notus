package main

import (
	"gorm.io/driver/postgres"
	"log"
	"notus/handlers"
	"notus/repo"
	"notus/service"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(postgres.Open("postgres://postgres:postgres@localhost:5432/notus?sslmode=disable"), &gorm.Config{})
	if err != nil {
		log.Fatalln(err)
	}

	db.Exec("CREATE EXTENSION IF NOT EXISTS vector")
	err = db.AutoMigrate(&repo.Note{}, &repo.Tag{}, &repo.Edge{})
	if err != nil {
		log.Fatalln(err.Error())
	}

	noteRepo := repo.NewUserRepo(db)
	embeddingService := service.NewNomicService("http://localhost:11434/api/embeddings", "nomic-embed-text")
	noteService := service.NewNoteService(noteRepo, embeddingService)
	noteHandler := handlers.NewNoteHandler(noteService)

	app := fiber.New(fiber.Config{})

	api := app.Group("/api/v1")

	notes := api.Group("/notes")
	notes.Get("/search", noteHandler.SearchNotes)
	notes.Get("/:id", noteHandler.GetNote)
	notes.Get("/", noteHandler.ListNotes)
	notes.Post("", noteHandler.CreateNote)
	notes.Delete("/:id", noteHandler.DeleteNote)

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Listen(":3000")
}
