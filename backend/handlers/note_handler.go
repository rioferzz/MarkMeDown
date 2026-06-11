package handlers

import (
"net/http"
"strconv"
"markmedown/models"
"markmedown/services"
"github.com/gin-gonic/gin"
)

type NoteHandler struct {
svc services.NoteService
}

func NewNoteHandler(svc services.NoteService) *NoteHandler {
return &NoteHandler{svc}
}

type createNoteInput struct {
Title      string `json:"title" binding:"required"`
Content    string `json:"content" binding:"required"`
Status     string `json:"status"`
CategoryID *uint  `json:"category_id"`
TagIDs     []uint `json:"tag_ids"`
}

// CreateNote
// @Summary      Create a note
// @Tags         Notes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        input body createNoteInput true "Note data"
// @Success      201  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /notes [post]
func (h *NoteHandler) Create(c *gin.Context) {
userID := c.GetUint("userID")
var input createNoteInput
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
if input.Status == "" {
input.Status = "active"
}
note, err := h.svc.Create(userID, input.Title, input.Content, input.Status, input.CategoryID, input.TagIDs)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Note created", "data": note})
}

// GetAll
// @Summary      List notes with pagination, search, filter
// @Tags         Notes
// @Security     BearerAuth
// @Produce      json
// @Param        page    query     int     false  "Page number"
// @Param        limit   query     int     false  "Items per page"
// @Param        search  query     string  false  "Search by title"
// @Param        status  query     string  false  "Filter by status"
// @Success      200     {object}  map[string]interface{}
// @Router       /notes [get]
func (h *NoteHandler) GetAll(c *gin.Context) {
userID := c.GetUint("userID")
page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
search := c.Query("search")
status := c.Query("status")

notes, total, err := h.svc.GetAll(userID, page, limit, search, status)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{
"success": true,
"message": "Notes retrieved",
"data":    notes,
"pagination": gin.H{
"page":  page,
"limit": limit,
"total": total,
},
})
}

// GetByID
// @Summary      Get a note by ID
// @Tags         Notes
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Note ID"
// @Success      200  {object}  map[string]interface{}
// @Router       /notes/{id} [get]
func (h *NoteHandler) GetByID(c *gin.Context) {
userID := c.GetUint("userID")
id, err := strconv.ParseUint(c.Param("id"), 10, 64)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid id"})
return
}
note, err := h.svc.GetByID(uint(id), userID)
if err != nil {
c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "note not found"})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Note found", "data": note})
}

// Update
// @Summary      Update a note
// @Tags         Notes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int             true  "Note ID"
// @Param        input body      createNoteInput true  "Updated data"
// @Success      200   {object}  map[string]interface{}
// @Router       /notes/{id} [put]
func (h *NoteHandler) Update(c *gin.Context) {
userID := c.GetUint("userID")
id, err := strconv.ParseUint(c.Param("id"), 10, 64)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid id"})
return
}
var input createNoteInput
if err := c.ShouldBindJSON(&input); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
return
}
note, err := h.svc.GetByID(uint(id), userID)
if err != nil {
c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "note not found"})
return
}
note.Title = input.Title
note.Content = input.Content
if input.Status != "" {
note.Status = input.Status
}
note.CategoryID = input.CategoryID
if err := h.svc.Update(note, input.TagIDs); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Note updated", "data": note})
}

// Delete
// @Summary      Soft delete a note
// @Tags         Notes
// @Security     BearerAuth
// @Param        id   path      int  true  "Note ID"
// @Success      200  {object}  map[string]interface{}
// @Router       /notes/{id} [delete]
func (h *NoteHandler) Delete(c *gin.Context) {
userID := c.GetUint("userID")
id, err := strconv.ParseUint(c.Param("id"), 10, 64)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid id"})
return
}
if err := h.svc.SoftDelete(uint(id), userID); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Note deleted"})
}

// ToggleFavorite
// @Summary      Toggle favorite status
// @Tags         Notes
// @Security     BearerAuth
// @Param        id   path      int  true  "Note ID"
// @Success      200  {object}  map[string]interface{}
// @Router       /notes/{id}/favorite [patch]
func (h *NoteHandler) ToggleFavorite(c *gin.Context) {
userID := c.GetUint("userID")
id, err := strconv.ParseUint(c.Param("id"), 10, 64)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid id"})
return
}
if err := h.svc.ToggleFavorite(uint(id), userID); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"success": true, "message": "Favorite toggled"})
}