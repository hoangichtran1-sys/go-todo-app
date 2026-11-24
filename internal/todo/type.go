package todo

import (
	"github.com/hoangichtran1-sys/go-todo-app/internal/json"
)

type CreateTodoRequest struct {
	Title string `json:"title" binding:"required,min=2,max=50"`
	Description *string  `json:"description"`
	Completed *bool `json:"completed"`
}

type GetTodoUri struct {
	ID string `uri:"id" binding:"required,uuid,min=1"`
}

type UpdateTodoRequest struct {
	Title *string `json:"title"`
	Description json.Optional[string] `json:"description"`
	Completed *bool `json:"completed"`
}