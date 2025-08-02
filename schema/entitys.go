package schema

import (
	"github.com/surrealdb/surrealdb.go/pkg/models"
)

// models
type NoteEntity struct {
	Record      models.RecordID `json:"id,omitempty"`
	Name    string `json:"name"`
	Content string `json:"content"`
}
type UserEntity struct {
	Record    models.RecordID `json:"id,omitempty"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
