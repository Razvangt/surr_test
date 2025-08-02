package main

import (
	"context"
	"log"
	"os"

	_ "whatever/docs" // Import generated docs
	ct "whatever/controller"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	surrealdb "github.com/surrealdb/surrealdb.go"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)



// @title My Awesome API
// @version 1.0
// @description This is a sample server for a Gin API with SurrealDB.
// @BasePath /api/v1
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	// Read connection details from environment variables
	dbHost := os.Getenv("DB_HOST")
	dbPORT := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbNamespace := os.Getenv("DB_NAMESPACE")
	dbDatabase := os.Getenv("DB_DATABASE")

	connectionString := "ws://" + dbHost + ":" + dbPORT

	// Connect to SurrealDB
	db, err := surrealdb.Connect(context.Background(), connectionString)
	if err != nil {
		log.Fatal("Failed to connect to SurrealDB:", err)
	}

	// Sign in to the database
	authData := &surrealdb.Auth{
		Username: dbUser,
		Password: dbPass,
	}
	if _, err := db.SignIn(context.Background(), authData); err != nil {
		log.Fatal("Failed to sign in to SurrealDB:", err)
	}

	// Set the namespace and database
	if err := db.Use(context.Background(), dbNamespace, dbDatabase); err != nil {
		log.Fatal("Failed to set namespace/database:", err)
	}

	// Now you can pass the 'db' client to your handlers
	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		v1.POST("/users", func(c *gin.Context) { ct.CreateUserHandler(db, c) })
		v1.GET("/users", func(c *gin.Context) { ct.GetUsersHandler(db, c) })
		v1.POST("/notes", func(c *gin.Context) { ct.CreateNoteHandler(db, c) })
		v1.GET("/notes", func(c *gin.Context) { ct.GetNotesHandler(db, c) })
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":8080")
}
