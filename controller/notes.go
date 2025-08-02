package controller

import (
	"net/http"
	sc "whatever/schema"
	sv "whatever/services/note"
	"github.com/gin-gonic/gin"
	surrealdb "github.com/surrealdb/surrealdb.go"
)

// @Summary Create a new note
// @Description Creates a new note record in the database
// @Accept json
// @Produce json
// @Param note body sc.NoteIn true "Note data"
// @Success 201 {object}   sc.Note"The created note"
// @Failure 400 {string}   string "Bad Request"
// @Failure 500 {string}   string "Internal Server Error"
// @Router /notes [post]
func CreateNoteHandler(db *surrealdb.DB, c *gin.Context) {
	var newNote sc.NoteIn
	if err := c.ShouldBindJSON(&newNote); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdUser, err := sv.CreateNote(db,newNote)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create note"})
		return
	}

	c.JSON(http.StatusCreated, createdUser)
}

// @Summary Get all notes
// @Description Retrieves all notes records from the database
// @Accept json
// @Produce json
// @Success 200 {array} sc.Note"List of notes"
// @Failure 500 {string} string "Internal Server Error"
// @Router /notes [get]
func GetNotesHandler(db *surrealdb.DB, c *gin.Context) {
	notes, err :=  sv.FindNotes(db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get notes"})
		return
	}
	c.JSON(http.StatusOK, notes)
}

