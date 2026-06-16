package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware
	"oj.com/middleware"
	"oj.com/service"
)

func Router() *gin.Engine {
	r := gin.Default()

	// allow CORS from local frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3555"},
		AllowCredentials: true,
	}))

	// swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// problem
	r.GET("/problem-list", service.GetProblemList)
	r.GET("/problem/:id", service.GetProblemDetail)
	r.POST("/problem", middleware.AuthCheck(), service.CreateProblem) // cannot do by admin
	r.PUT("/problem/:id", middleware.AuthCheck(), nil)
	r.DELETE("/problem/:id", middleware.AuthCheck(), nil)

	//submit
	r.POST("/submit", service.CreateSubmit)
	r.GET("/submit-list", service.GetProblemList)

	//test case
	r.GET("/testcase-list", service.GetTestCaseList)
	r.POST("/testcase", service.CreateTestCase)
	r.PUT("/testcase/:id", service.UpdateTestCase)
	r.DELETE("/testcase/:id", service.DelTestCase)

	// category
	r.GET("/category-list", service.GetCategoryList)
	r.POST("/category", service.CreateCategory)
	r.PUT("/category/:id", service.ModifyCategory)
	r.DELETE("/category/:id", service.DeleteCategory)

	// user
	r.GET("/user-detail", service.GetUserDetail)
	r.GET("/user-submit", service.GetUserSubmit)
	r.GET("/user-rank", service.GetRankList)
	r.Any("/login", service.Login)
	r.GET("/oath/github/callback", service.OathCallback)
	return r
}
