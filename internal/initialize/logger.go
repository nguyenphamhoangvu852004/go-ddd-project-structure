package initialize

import (
	"go-ddd-project-structure/global"
	"go-ddd-project-structure/pkg/logger"
)

func InitLogger() {
	global.Logger = logger.NewLogger(global.Config.Log)
}
