package handlers

import (
"net/http"
"markmedown/services"
"github.com/gin-gonic/gin"
)

type AuthHandler struct {
svc services.AuthService
}

func NewAuthHandler(svc services.AuthService) *AuthHandler {
return &AuthHandler{svc}
}

type authInput struct {
Email    string `json:"email" binding:"required,email"`
Password string `json:"password" binding:"required,min=8"`
}

// Register
// @Summary      Register a new user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        input body authInput true "Registration details"
// @Success      201  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
var input authInput
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
user, err := h.svc.Register(input.Email, input.Password)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusCreated, gin.H{"success": true, "message": "user registered", "data": user})
}

// Login
// @Summary      Login
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        input body authInput true "Credentials"
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
var input authInput
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
token, err := h.svc.Login(input.Email, input.Password)
if err != nil {
c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "login successful", "data": gin.H{"token": token}})
}