package initialize

import (
	"github.com/gin-gonic/gin"
)

func Run() (*gin.Engine, int) {
	LoadConfig()
	InitLogger()
	InitMysqlC()
	InitRedis()
	gE, port := InitRouter()
	return gE, port
}
