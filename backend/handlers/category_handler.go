package handlers

import (
"net/http"
"strconv"
"markmedown/models"
"markmedown/repositories"
"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
repo repositories.CategoryRepository
}

func NewCategoryHandler(repo repositories.CategoryRepository) *CategoryHandler {
return &CategoryHandler{repo}
}

func (h *CategoryHandler) Create(c *gin.Context) {
userID := c.GetUint("userID")
var input struct {
Name string `json:"name" binding:"required"`
}
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
cat := models.Category{Name: input.Name, UserID: userID}
if err := h.repo.Create(&cat); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Category created", "data": cat})
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
userID := c.GetUint("userID")
cats, err := h.repo.FindByUser(userID)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Categories retrieved", "data": cats})
}

func (h *CategoryHandler) Update(c *gin.Context) {
userID := c.GetUint("userID")
id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
cat, err := h.repo.FindByID(uint(id), userID)
if err != nil {
c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "not found"})
return
}
var input struct {
Name string `json:"name" binding:"required"`
}
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
cat.Name = input.Name
if err := h.repo.Update(cat); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Category updated", "data": cat})
}

func (h *CategoryHandler) Delete(c *gin.Context) {
userID := c.GetUint("userID")
id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
if err := h.repo.Delete(uint(id), userID); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Category deleted"})
}