package note

import (
	"context"
	surrealdb "github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	sc "whatever/schema"
)

func CreateNote(db *surrealdb.DB, note sc.NoteIn) (sc.Note, error) {
	createdNote, err := surrealdb.Create[sc.NoteEntity](context.Background(), db, models.Table("notes"), note)
	if err != nil {
		return sc.Note{}, err
	}
	no := sc.Note{
		Content: createdNote.Content,
		Name:    createdNote.Name,
		ID:      createdNote.Record.ID,
	}
	return no, nil
}

func FindNotes(db *surrealdb.DB) ([]sc.Note, error) {
	notes, err := surrealdb.Select[[]sc.NoteEntity](context.Background(), db, "notes")

	if err != nil {
		return nil, err
	}
	noo := make([]sc.Note, 0, len(*notes))

	for _, note := range *notes {
		no := sc.Note{
			Content: note.Content,
			Name:    note.Name,
			ID:      note.Record.ID,
		}
		noo = append(noo, no)
	}

	return noo, nil
}
