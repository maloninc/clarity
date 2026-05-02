package infra

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"

	"todo-web-backend/domain"
)

type SQLiteTodoStore struct {
	db *sql.DB
}

func NewSQLiteTodoStore(db *sql.DB) (*SQLiteTodoStore, error) {
	store := &SQLiteTodoStore{db: db}
	if err := store.initSchema(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *SQLiteTodoStore) initSchema() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			status TEXT NOT NULL
		)
	`)
	return err
}

func (s *SQLiteTodoStore) InsertTodo(todo domain.Todo) (domain.Todo, error) {
	_, err := s.db.Exec(`INSERT INTO todos(id, title, status) VALUES(?, ?, ?)`, todo.ID, todo.Title, todo.Status)
	if err != nil {
		return domain.Todo{}, err
	}
	return todo, nil
}

func (s *SQLiteTodoStore) ListOpenTodos() ([]domain.Todo, error) {
	rows, err := s.db.Query(`SELECT id, title, status FROM todos WHERE status = ? ORDER BY rowid ASC`, domain.TodoStatusOpen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []domain.Todo
	for rows.Next() {
		var todo domain.Todo
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Status); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if todos == nil {
		todos = []domain.Todo{}
	}
	return todos, nil
}

func (s *SQLiteTodoStore) ExistsTodoByID(todoID domain.TodoID) (bool, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM todos WHERE id = ?`, todoID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *SQLiteTodoStore) FindTodoByID(todoID domain.TodoID) (domain.Todo, error) {
	var todo domain.Todo
	err := s.db.QueryRow(`SELECT id, title, status FROM todos WHERE id = ?`, todoID).Scan(&todo.ID, &todo.Title, &todo.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Todo{}, domain.ErrTodoNotFound
	}
	if err != nil {
		return domain.Todo{}, err
	}
	return todo, nil
}

func (s *SQLiteTodoStore) UpdateTodo(todo domain.Todo) (domain.Todo, error) {
	result, err := s.db.Exec(`UPDATE todos SET title = ?, status = ? WHERE id = ?`, todo.Title, todo.Status, todo.ID)
	if err != nil {
		return domain.Todo{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return domain.Todo{}, err
	}
	if rows == 0 {
		return domain.Todo{}, domain.ErrTodoNotFound
	}
	return todo, nil
}
