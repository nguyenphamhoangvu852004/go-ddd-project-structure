package main

import (
	"go-ddd-project-structure/internal/initialize"
	"strconv"
)

func main() {
	gE, port := initialize.Run()

	gE.Run(":" + strconv.Itoa(port))
}
