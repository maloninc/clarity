package infra

import (
	"fmt"
	"time"

	"todo-web-backend/domain"
)

type TimeIDGenerator struct{}

func (TimeIDGenerator) Generate() domain.TodoID {
	return domain.TodoID(fmt.Sprintf("todo-%d", time.Now().UnixNano()))
}
