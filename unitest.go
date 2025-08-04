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
	ID     uint   `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type AddNewBook struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}
type BookRepository interface { //set of methods signature for Book Repository
	FindAll() ([]Book, error)
}

type bookRepositoryI struct {
	db *gorm.DB // db is the database connection, A pointer to a GORM database connection
}

func (r *bookRepositoryI) FindAll() ([]Book, error) { // FindAll retrieves all books from the database
	var books []Book               // books is a slice to hold all books
	err := r.db.Find(&books).Error // Find all books in the database
	return books, err              // Return the slice of books and any error that occurred
}

var (
	db             *gorm.DB       // db is the global variable for the database connection
	bookRepository BookRepository // bookRepository is the global variable for the book repository interface
)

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

	bookRepository = &bookRepositoryI{db: db} // Initialize the book repository
}

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			//log.Println("Error occurred:", err)
			return c.Status(500).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",                            // or i can use "http://localhost:3000" at the position of star so that it can only be accessed from this origin.
		AllowHeaders: "Origin, Content-Type, Accept", //accept request from any origin
	}))
	app.Use(logger.New())

	app.Get("/books", getAllBooks)

	log.Println("Server started running")
	log.Fatal(app.Listen(":3000"))
}

func getAllBooks(c *fiber.Ctx) error {
	books, err := bookRepository.FindAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve books"})
	}
	return c.JSON(books)
}
