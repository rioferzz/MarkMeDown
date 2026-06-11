package handlers

import (
"net/http"
"strconv"
"markmedown/models"
"markmedown/repositories"
"github.com/gin-gonic/gin"
)

type TagHandler struct {
repo repositories.TagRepository
}

func NewTagHandler(repo repositories.TagRepository) *TagHandler {
return &TagHandler{repo}
}

func (h *TagHandler) Create(c *gin.Context) {
userID := c.GetUint("userID")
var input struct {
Name string `json:"name" binding:"required"`
}
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
tag := models.Tag{Name: input.Name, UserID: userID}
if err := h.repo.Create(&tag); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Tag created", "data": tag})
}

func (h *TagHandler) GetAll(c *gin.Context) {
userID := c.GetUint("userID")
tags, err := h.repo.FindByUser(userID)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Tags retrieved", "data": tags})
}

func (h *TagHandler) Delete(c *gin.Context) {
userID := c.GetUint("userID")
id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
if err := h.repo.Delete(uint(id), userID); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Tag deleted"})
}