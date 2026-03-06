package routes

import (
	"github.com/gin-gonic/gin"

	controller "github.com/jafarkhan83/MagicStreamMovies/Server/MagicStreamMoviesServer/controllers"
	"github.com/jafarkhan83/MagicStreamMovies/Server/MagicStreamMoviesServer/middleware"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.Use(middleware.AuthMiddleWare())

	router.GET("/movie/:imdb_id", controller.GetMovie(client))
	router.GET("/recommendedmovies", controller.GetRecommendedMovies(client))
	router.POST("/addmovie", controller.AddMovie(client))
	router.PATCH("/updatereview/:imdb_id", controller.AdminReviewUpdate(client))
}
