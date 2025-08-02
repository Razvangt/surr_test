package controller

import (
	"log"
	"net/http"
	sc "whatever/schema"
	sv "whatever/services/user"

	"github.com/gin-gonic/gin"
	surrealdb "github.com/surrealdb/surrealdb.go"
)

// @Summary Create a new user
// @Description Creates a new user record in the database
// @Accept json
// @Produce json
// @Param user body sc.UserIn true "User data"
// @Success 201 {object} sc.User "The created user"
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users [post]
func CreateUserHandler(db *surrealdb.DB, c *gin.Context) {
	var newUser sc.UserIn
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdUser, err := sv.CreateUser(db,newUser)
	if err != nil {
		log.Default().Println(err.Error());
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, createdUser)
}

// @Summary Get all users
// @Description Retrieves all user records from the database
// @Accept json
// @Produce json
// @Success 200 {array} sc.User "List of users"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users [get]
func GetUsersHandler(db *surrealdb.DB, c *gin.Context) {
	users, err := sv.FindUsers(db)
	if err != nil {
		log.Default().Println(err.Error());
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

