package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/hoangichtran1-sys/go-todo-app/internal/queue"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
	"github.com/teris-io/shortid"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	FindByEmail(ctx context.Context, email string) (repository.User, error)
	FindByID(ctx context.Context, id string) (repository.FindUserByIDRow, error)
	CreateUserNormal(ctx context.Context, data repository.InsertUserNormalParams) (repository.InsertUserNormalRow, error)
	CreateUserGuest(ctx context.Context, data repository.InsertUserGuestParams) (repository.InsertUserGuestRow, error)
	AddToBlacklist(ctx context.Context, key string, expires time.Duration) error
	AddToListBan(ctx context.Context, email string) error
	ShowListBan(ctx context.Context) ([]string, error)
}

type handler struct {
	service Service
	secret string
	eq chan queue.EmailJob
}

func NewHandler(service Service, secret string, emailQueue chan queue.EmailJob) *handler {
	return &handler{
		service:  service,
		secret: secret,
		eq: emailQueue,
	}
}

func (h *handler) RegisterHandler(c *gin.Context) {
	var registerRequest RegisterRequest

	if err := c.ShouldBindJSON(&registerRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "jsonReq" + err.Error()})
		return
	}

	if (len(registerRequest.Password) < 6) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password must be at least 6 characters long!"})
		return
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(registerRequest.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password " + err.Error()})
		return
	}

	id, err := uuid.NewV7()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate uuid " + err.Error()})
	}

	user := repository.InsertUserNormalParams{
		ID: id,
		Name: registerRequest.Name,
		Email: registerRequest.Email,
		Password: string(hashPassword),
	}

	createUser, err := h.service.CreateUserNormal(c, user)

	if (err != nil) {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email already registered"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user: " + err.Error()})
		return
	}

	h.eq <- queue.EmailJob{To: createUser.Email, Subject: "Why are you not using go-mail yet?", Body: "You won't need a sales pitch. It's FOSS."}

	c.JSON(http.StatusCreated, createUser)
}

func (h *handler) LoginHandler(c *gin.Context) {
	var loginRequest LoginRequest

	if err := c.BindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.FindByEmail(c, loginRequest.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginRequest.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}



	// map[string]interface{}
	// map[string]any{}
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"jti": shortid.MustGenerate(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	slog.Info(h.secret)
	tokenString, err := token.SignedString([]byte(h.secret))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token: " + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, LoginResponse{ Token: tokenString })
}

func (h *handler) LoginWithGuestHandler(c *gin.Context) {
	randomName := gofakeit.Name()
	randomEmail := gofakeit.Email()
	randomPassword := gofakeit.Password(true, false, true, true, true, 8)

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password " + err.Error()})
		return
	}

	id, err := uuid.NewV7()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate uuid " + err.Error()})
	}

	user := repository.InsertUserGuestParams{
		ID: id,
		Name: randomName,
		Email: randomEmail,
		Password: string(hashPassword),
		Type: repository.UserTypeGuest,
	}

	createUser, err := h.service.CreateUserGuest(c, user)

	if (err != nil) {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email already registered"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user: " + err.Error()})
		return
	}

	// map[string]interface{}
	// map[string]any{}
	claims := jwt.MapClaims{
		"user_id": createUser.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"jti": shortid.MustGenerate(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(h.secret))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token: " + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, LoginResponse{ Token: tokenString })
}

func (h *handler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User ID not found in context"})
		return
	}

	user, err := h.service.FindByID(c, userID.(string))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" : "Failed to get user with error: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *handler) LogoutHandler(c *gin.Context) {
	exp, exists := c.Get("exp")

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Exp not found in context"})
		return
	}

	jti, exists := c.Get("jti")

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Jti not found in context"})
		return
	}

	expirationTime := time.Unix(exp.(int64), 0)
	key := jti.(string)
	duration := time.Until(expirationTime)

	err := h.service.AddToBlacklist(c, "blacklist:token:" + key, duration)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	
	c.JSON(http.StatusNoContent, nil)
}

func (h *handler) BanUserHandler(c *gin.Context) {
	var banRequest BanRequest

	if err := c.BindJSON(&banRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.AddToListBan(c, banRequest.Email)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.eq <- queue.EmailJob{To: banRequest.Email, Subject: "You ban?", Body: "You won't need a sales pitch. It's FOSS."}

	c.JSON(http.StatusOK, gin.H{"message": "Ban user successful"})
}

func (h *handler) ShowListBan(c *gin.Context) {
	data, err := h.service.ShowListBan(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}