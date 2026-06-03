package main

import (
	"os"
)

// @title Go Web Template API
// @version dev
// @description Reusable Go REST API backend template.
// @BasePath /
// @schemes http
func main() {
	if err := execute(); err != nil {
		os.Exit(1)
	}
}
