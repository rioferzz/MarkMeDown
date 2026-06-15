package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "markmedown/config"
    "markmedown/models"
    "markmedown/repositories"
    "markmedown/services"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
)

func setupAuthHandler(t *testing.T) (*AuthHandler, *gin.Engine) {
    gin.SetMode(gin.TestMode)
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    assert.NoError(t, err)
    db.AutoMigrate(&models.User{})
    repo := repositories.NewUserRepository(db)
    cfg := &config.Config{JWTSecret: "test-secret"}
    svc := services.NewAuthService(repo, cfg)
    handler := NewAuthHandler(svc)

    r := gin.New()
    r.POST("/register", handler.Register)
    r.POST("/login", handler.Login)
    return handler, r
}

func TestRegisterHandler_Success(t *testing.T) {
    _, r := setupAuthHandler(t)
    body := `{"email":"test@example.com","password":"password123"}`
    req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    assert.Equal(t, http.StatusCreated, w.Code)
    var resp map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &resp)
    assert.Equal(t, true, resp["success"])
}

func TestRegisterHandler_ShortPassword(t *testing.T) {
    _, r := setupAuthHandler(t)
    body := `{"email":"short@test.com","password":"12345"}`
    req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLoginHandler_Success(t *testing.T) {
    _, r := setupAuthHandler(t)
    // Register first
    r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/register",
        bytes.NewBufferString(`{"email":"login@test.com","password":"password123"}`)))
    // Login
    req, _ := http.NewRequest("POST", "/login", bytes.NewBufferString(`{"email":"login@test.com","password":"password123"}`))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusOK, w.Code)
    var resp map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &resp)
    assert.NotEmpty(t, resp["data"].(map[string]interface{})["token"])
}