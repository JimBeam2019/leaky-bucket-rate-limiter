package main

import (
	"leaky-bucket-rate-limiter/api"
)

func main() {
	webRouter := api.InitRouter()

	router := webRouter.HandleBucketApi()

	router.Run(":8080")
}
