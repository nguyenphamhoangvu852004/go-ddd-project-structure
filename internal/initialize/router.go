package initialize

import (
	"go-ddd-project-structure/global"

	"github.com/gin-gonic/gin"
)

func InitRouter() (*gin.Engine, int) {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	return r, global.Config.Server.Port
}
