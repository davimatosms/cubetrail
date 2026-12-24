package domain

import (
	"strings"
	"unicode/utf8"
)

const (
	maxTodos      = 30
	maxTodoLength = 200
)

// TodoStatus is how far a step of the work is.
type TodoStatus string

const (
	TodoPending    TodoStatus = "pending"
	TodoInProgress TodoStatus = "in_progress"
	TodoDone       TodoStatus = "done"
)

// Todo is one step of a long work, shown in the conversation.
type Todo struct {
	Text   string     `json:"text"`
	Status TodoStatus `json:"status"`
}

// ValidateTodos returns the list with trimmed texts.
func ValidateTodos(todos []Todo) ([]Todo, error) {
	if len(todos) > maxTodos {
		return nil, invalid("todos", "use up to 30 steps")
	}
	clean := make([]Todo, len(todos))
	for index, todo := range todos {
		todo.Text = strings.Join(strings.Fields(todo.Text), " ")
		if todo.Text == "" || utf8.RuneCountInString(todo.Text) > maxTodoLength {
			return nil, invalid("todos", "each step needs a text with up to 200 characters")
		}
		switch todo.Status {
		case TodoPending, TodoInProgress, TodoDone:
		default:
			return nil, invalid("todos", "the status is pending, in_progress or done")
		}
		clean[index] = todo
	}
	return clean, nil
}
