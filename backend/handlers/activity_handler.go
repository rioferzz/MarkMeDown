package handlers

import (
"net/http"
"strconv"
"markmedown/repositories"
"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
repo repositories.ActivityRepository
}

func NewActivityHandler(repo repositories.ActivityRepository) *ActivityHandler {
return &ActivityHandler{repo}
}

func (h *ActivityHandler) GetRecent(c *gin.Context) {
userID := c.GetUint("userID")
limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
logs, err := h.repo.GetByUser(userID, limit)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Activity log", "data": logs})
}