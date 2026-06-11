package routes

import (
"markmedown/config"
"markmedown/handlers"
"markmedown/middleware"
"markmedown/repositories"
"markmedown/services"
"github.com/gin-gonic/gin"
swaggerFiles "github.com/swaggo/files"
ginSwagger "github.com/swaggo/gin-swagger"
"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
r := gin.Default()

// Swagger
r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

// Repos
userRepo := repositories.NewUserRepository(db)
noteRepo := repositories.NewNoteRepository(db)
catRepo := repositories.NewCategoryRepository(db)
tagRepo := repositories.NewTagRepository(db)
activityRepo := repositories.NewActivityRepository(db)

// Services
cfg := config.Load()
authSvc := services.NewAuthService(userRepo, cfg)
noteSvc := services.NewNoteService(noteRepo, tagRepo, activityRepo)

// Handlers
authH := handlers.NewAuthHandler(authSvc)
noteH := handlers.NewNoteHandler(noteSvc)
catH := handlers.NewCategoryHandler(catRepo)
tagH := handlers.NewTagHandler(tagRepo)
actH := handlers.NewActivityHandler(activityRepo)

v1 := r.Group("/api/v1")
{
auth := v1.Group("/auth")
{
auth.POST("/register", authH.Register)
auth.POST("/login", authH.Login)
}

protected := v1.Group("")
protected.Use(middleware.AuthMiddleware(authSvc))
{
protected.POST("/notes", noteH.Create)
protected.GET("/notes", noteH.GetAll)
protected.GET("/notes/:id", noteH.GetByID)
protected.PUT("/notes/:id", noteH.Update)
protected.DELETE("/notes/:id", noteH.Delete)
protected.PATCH("/notes/:id/favorite", noteH.ToggleFavorite)

protected.POST("/categories", catH.Create)
protected.GET("/categories", catH.GetAll)
protected.PUT("/categories/:id", catH.Update)
protected.DELETE("/categories/:id", catH.Delete)

protected.POST("/tags", tagH.Create)
protected.GET("/tags", tagH.GetAll)
protected.DELETE("/tags/:id", tagH.Delete)

protected.GET("/activity", actH.GetRecent)
}
}

return r
}