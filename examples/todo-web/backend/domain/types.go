package domain

type TodoID string

type TodoStatus string

const (
	TodoStatusOpen      TodoStatus = "open"
	TodoStatusCompleted TodoStatus = "completed"
)

type Todo struct {
	ID     TodoID     `json:"id"`
	Title  string     `json:"title"`
	Status TodoStatus `json:"status"`
}

type CreateTodoRequest struct {
	Title string `json:"title"`
}

type CompleteTodoRequest struct {
	TodoID TodoID `json:"todoId"`
}
