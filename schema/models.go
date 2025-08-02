package schema

type NoteIn struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type Note struct {
	ID      any `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

type UserIn struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}


type User struct{
	ID    any    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
