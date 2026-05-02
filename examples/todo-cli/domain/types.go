package domain

type TodoID string
type TodoTitle string
type TodoStatus string

const (
	TodoStatusOpen      TodoStatus = "open"
	TodoStatusCompleted TodoStatus = "completed"
)

type Todo struct {
	ID     TodoID     `json:"id"`
	Title  TodoTitle  `json:"title"`
	Status TodoStatus `json:"status"`
}

type TodoList struct {
	Items []Todo `json:"items"`
}
