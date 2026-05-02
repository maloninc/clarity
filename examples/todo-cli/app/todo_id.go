package app

import (
	"fmt"
	"time"

	"todo-cli/domain"
)

func newTodoID() domain.TodoID {
	return domain.TodoID(fmt.Sprintf("todo-%d", time.Now().UnixNano()))
}
