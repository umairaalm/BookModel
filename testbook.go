package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// --------------------------- Book Repository/model------------------------------------------------//
type Book struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// DTO for creating a book
type CreateBookRequest struct { // CreateBookRequest is used to parse the request body for creating a book
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// -----------------------------------------------------------------------------------//
var db *gorm.DB

func main() {

	// DB connection - using SQLite instead of PostgreSQL
	var err error
	db, err = gorm.Open(sqlite.Open("books.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Connection to database failed:", err)
	}

	//----------------------For auto-migration of the Book -----------------------------//

	if err := db.AutoMigrate(&Book{}); err != nil {
		log.Fatal("Failed to migrate Book model:", err)
	}

	// Seed sample data
	seedBooks()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			log.Println("Error:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})
	//----------------------Middleware---------------------------------//

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))
	app.Use(logger.New())

	//----------------------Task Routes ---------------------------------//
	// app.Get("/", func(c *fiber.Ctx) error {
	// 	return c.SendString(" Book API is running")
	// })

	app.Post("/books", createBook)
	app.Get("/books", getAllBooks)
	app.Get("/books/:id", getBookByID)
	app.Delete("/books/:id", deleteBookByID)

	// Start server
	log.Println(" Server is running on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}

//------------------------------ Handlers--------------------------------//

func createBook(c *fiber.Ctx) error {
	var req CreateBookRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}
	if req.Title == "" || req.Author == "" || req.Year <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Title, Author, and Year are required"})
	}
	book := Book{
		Title:  req.Title,
		Author: req.Author,
		Year:   req.Year,
	}
	if err := db.Create(&book).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create book"})
	}
	return c.Status(fiber.StatusCreated).JSON(book)
}

func getAllBooks(c *fiber.Ctx) error {
	var books []Book
	if err := db.Find(&books).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"Error": "Failed to retrieve books"})
	}
	return c.JSON(books)
}

func getBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var book Book
	if err := db.First(&book, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Book not found"})
	}
	return c.JSON(book)
}

func deleteBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := db.Delete(&Book{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete book"})
	}
	return c.JSON(fiber.Map{"message": "Book deleted successfully"})
}

// -------------------------- Seed book----------------------------//
func seedBooks() {
	var count int64
	db.Model(&Book{}).Count(&count)
	if count > 0 {
		log.Println(":blue_book: Books already seeded.")
		return
	}
	books := []Book{
		{Title: "Current Affairs", Author: "Ikram Rabbani", Year: 2024},
		{Title: "Mechanical Vibration", Author: "Daniyal Worth", Year: 2019},
		{Title: "Thermodynamics", Author: "Lizaa", Year: 2020},
		{Title: "Internal Combustion Engine", Author: "Dorth Wollake", Year: 2018},
		{Title: "Clean Code", Author: "Robert C. Martin", Year: 2008},
		{Title: "The Go Programming Language", Author: "Alan A. A. Donovan", Year: 2015},
		{Title: "Design Patterns", Author: "Erich Gamma", Year: 1994},
	}
	if err := db.Create(&books).Error; err != nil {
		log.Println(" Failed to seed books:", err)
	} else {
		log.Println(" Sample books seeded into the database.")
	}
}
