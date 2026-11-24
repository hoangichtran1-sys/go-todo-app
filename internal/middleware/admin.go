package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
	"github.com/jackc/pgx/v5"
)

func AdminMiddleware(repo *repository.Queries, admin string) gin.HandlerFunc {
	return func (c *gin.Context) {
		userId, exists := c.Get("user_id")
	
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
			c.Abort()
			return
		}
	
		parseUserId, err := uuid.Parse(userId.(string))
	
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		currentUser, err := repo.FindUserByID(c, parseUserId)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
				c.Abort()
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		if currentUser.Email != admin {
			c.JSON(http.StatusForbidden, gin.H{"error": "User not role admin"})
			c.Abort()
			return
		}

		c.Next()
	}
}