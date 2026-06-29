package api

import (
	"leaky-bucket-rate-limiter/core"
	"leaky-bucket-rate-limiter/domain"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type WebRouter struct {
	Router  *gin.Engine
	limiter *domain.RateLimiter
}

// # Initialise router
//   - Load environment variables
//   - Set default Gin router engine
//   - Set global rate limiter
func InitRouter() WebRouter {

	var (
		capacity int
		leakRate float64
	)

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")

		capacity, leakRate = 5, 1.0
	} else {
		capacity, err = strconv.Atoi(os.Getenv("capacity"))
		if err != nil {
			log.Printf("Invalid Capacity value: %v\n", err)
			capacity = 5
		}

		leakRate, err = strconv.ParseFloat(os.Getenv("leak_rate"), 64)
		if err != nil {
			log.Printf("Invalid Leak Rate value: %v\n", err)
			leakRate = 1.0
		}
	}

	return WebRouter{
		Router:  gin.Default(),
		limiter: domain.CreateRateLimiter(capacity, leakRate),
	}
}

// # Handle Bucket APIs
//   - POST /allow
//   - GET /users/{user_id}/bucket
func (wr WebRouter) HandleBucketApi() *gin.Engine {
	wr.Router.POST("allow", func(ctx *gin.Context) {
		var userBucketRequest domain.UserBucketRequest

		if err := ctx.ShouldBindJSON(&userBucketRequest); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request"})
			return
		}

		trimUserId, err := evalUserId(userBucketRequest.UserId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userBucketRequest.UserId = trimUserId

		if err := evalTimestamp(userBucketRequest.Timestamp); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		isAllowed, limiter, err := core.AllowRequest(
			wr.limiter, userBucketRequest.UserId, userBucketRequest.Timestamp,
		)
		if err != nil {
			ctx.JSON(http.StatusTooManyRequests, gin.H{
				"allowed": isAllowed,
				"user_id": userBucketRequest.UserId,
				"reason":  err.Error(),
				"bucket":  limiter.Buckets[userBucketRequest.UserId],
			})
			return
		}

		bucket, err := core.GetBucketState(&limiter, userBucketRequest.UserId)
		if err != nil {
			ctx.JSON(http.StatusTooManyRequests, gin.H{
				"allowed": isAllowed,
				"user_id": userBucketRequest.UserId,
				"reason":  err.Error(),
				"bucket":  limiter.Buckets[userBucketRequest.UserId],
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"allowed": isAllowed,
			"user_id": userBucketRequest.UserId,
			"bucket":  bucket,
		})
	})

	wr.Router.GET("users/:user_id/bucket", func(ctx *gin.Context) {
		userId := ctx.Param("user_id")

		if _, err := evalUserId(userId); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		bucket, err := core.GetBucketState(wr.limiter, userId)
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"user_id": userId,
			"bucket":  bucket,
		})
	})

	return wr.Router
}
