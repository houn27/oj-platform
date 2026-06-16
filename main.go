package main

import (
	// swagger embed files
	// gin-swagger middleware

	_ "oj.com/docs"
	"oj.com/router"
)

func main() {
	r := router.Router()
	r.Run(":8080")
}
