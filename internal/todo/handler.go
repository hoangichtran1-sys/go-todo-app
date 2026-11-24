package todo

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	CreateTodo(ctx context.Context, data repository.InsertTodoParams) (repository.Todo, error)
	FindAllTodos(ctx context.Context, userId uuid.UUID) ([]repository.Todo, error)
	FindTodoByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (repository.Todo, error)
	UpdateTodo(ctx context.Context, data repository.UpdateTodoParams) error
	DeleteTodo(ctx context.Context, id uuid.UUID, userId uuid.UUID) error
}

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

var DEFAULT_COMPLETED = false

func (h *handler) CreateTodo(c *gin.Context) {
	var createTodoRequest CreateTodoRequest

	if err := c.ShouldBindJSON(&createTodoRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
		return
	}

	parseUserId, err := uuid.Parse(userId.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, err := uuid.NewV7()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate uuid " + err.Error()})
	}

	todo := repository.InsertTodoParams{
		ID: id,
		UserID: parseUserId,
		Title: createTodoRequest.Title,
		Description: createTodoRequest.Description,
		Completed: createTodoRequest.Completed,
	}
		

	createTodo, err := h.service.CreateTodo(c, todo)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createTodo)
}

func (h *handler) UpdateTodo(c *gin.Context) {
	userId, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
		return
	}

	parseUserId, err := uuid.Parse(userId.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var getTodoUri GetTodoUri
	if err := c.ShouldBindUri(&getTodoUri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalid error: " + err.Error()})
		return
	}

	parseId, err := uuid.Parse(getTodoUri.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateTodoRequest UpdateTodoRequest
	if err := c.ShouldBindJSON(&updateTodoRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.service.FindTodoByID(c, parseUserId, parseId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	todoUpdateData := repository.UpdateTodoParams{
		ID: existing.ID,
		UserID: existing.UserID,
		Title: updateTodoRequest.Title,
		UpdateDescription: updateTodoRequest.Description.Set,
		Description: updateTodoRequest.Description.Value,
		Completed: updateTodoRequest.Completed,
	}

	 if err := h.service.UpdateTodo(c, todoUpdateData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
	 }

	 c.JSON(http.StatusOK, gin.H{"message": "Update todo successful", "todoID": existing.ID})
}

func (h *handler) DeleteTodo(c *gin.Context) {
	userId, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
		return
	}

	parseUserId, err := uuid.Parse(userId.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var getTodoUri GetTodoUri
	if err := c.ShouldBindUri(&getTodoUri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalid error: " + err.Error()})
		return
	}

	parseId, err := uuid.Parse(getTodoUri.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.service.FindTodoByID(c, parseUserId, parseId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	 if err := h.service.DeleteTodo(c, existing.ID, existing.UserID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
	 }

	 c.JSON(http.StatusOK, gin.H{"message": "Delete todo successful", "todoID": existing.ID})
}

func (h *handler) GetAllTodos(c *gin.Context) {
	userId, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
		return
	}

	parseUserId, err := uuid.Parse(userId.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	todos, err := h.service.FindAllTodos(c, parseUserId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, todos)
}

func (h *handler) GetOneTodo(c *gin.Context) {
	userId, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
		return
	}

	parseUserId, err := uuid.Parse(userId.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var getTodoUri GetTodoUri
	if err := c.ShouldBindUri(&getTodoUri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalid error: " + err.Error()})
		return
	}

	parseId, err := uuid.Parse(getTodoUri.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	todo, err := h.service.FindTodoByID(c, parseUserId, parseId)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, todo)
}