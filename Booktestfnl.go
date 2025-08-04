package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//------------------------ Bookdb & DaTa transfer Object ----------------------------//

type Book struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type AddNewBook struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

//------------------------ Repository Interface ----------------------------//

type BookRepository interface {
	Create(book *Book) error
	FindAll() ([]Book, error)
	FindByID(id string) (*Book, error)
	Delete(id string) error
}

//------------------------ Repository Implementation ------------------------//

type bookRepositoryImpl struct {
	db *gorm.DB
}

func (r *bookRepositoryImpl) Create(book *Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepositoryImpl) FindAll() ([]Book, error) {
	var books []Book
	err := r.db.Find(&books).Error
	return books, err
}

func (r *bookRepositoryImpl) FindByID(id string) (*Book, error) {
	var book Book
	err := r.db.First(&book, id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepositoryImpl) Delete(id string) error {
	return r.db.Delete(&Book{}, id).Error
}

var (
	db             *gorm.DB
	bookRepository BookRepository
)

//------------------------ Initialize DB --------------------------//

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	dsn := "host=localhost user=postgres password=aqkhan88 dbname=Bookdb port=5432 sslmode=disable"
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}

	err = db.AutoMigrate(&Book{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	bookRepository = &bookRepositoryImpl{db: db}
}

//------------------------ Main Function --------------------------//

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			log.Println("Error occurred:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))
	app.Use(logger.New())

	// Routes
	app.Post("/books", createBook)
	app.Get("/books", getAllBooks)
	app.Get("/books/:id", getBookByID)
	app.Delete("/books/:id", deleteBookByID)

	log.Println("🚀 Server running at http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}

//------------------------ Handlers -------------------------------//

func createBook(c *fiber.Ctx) error {
	var req AddNewBook

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
	}
	if req.Title == "" || req.Author == "" || req.Year <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Title, Author, and valid Year are required"})
	}

	book := Book{Title: req.Title, Author: req.Author, Year: req.Year}

	if err := bookRepository.Create(&book); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create book"})
	}

	return c.Status(fiber.StatusCreated).JSON(book)
}

func getAllBooks(c *fiber.Ctx) error {
	books, err := bookRepository.FindAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve books"})
	}
	return c.JSON(books)
}

func getBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	book, err := bookRepository.FindByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Book not found"})
	}
	return c.JSON(book)
}

func deleteBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := bookRepository.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete book"})
	}
	return c.JSON(fiber.Map{"message": "Book deleted successfully"})
}
