package middleware

import (
"net/http"
"strings"
"markmedown/services"
"github.com/gin-gonic/gin"
)

func AuthMiddleware(authService services.AuthService) gin.HandlerFunc {
return func(c *gin.Context) {
authHeader := c.GetHeader("Authorization")
if authHeader == "" {
c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "missing token"})
c.Abort()
return
}
parts := strings.SplitN(authHeader, " ", 2)
if len(parts) != 2 || parts[0] != "Bearer" {
c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "invalid token format"})
c.Abort()
return
}
userID, err := authService.ValidateToken(parts[1])
if err != nil {
c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": err.Error()})
c.Abort()
return
}
c.Set("userID", userID)
c.Next()
}
}