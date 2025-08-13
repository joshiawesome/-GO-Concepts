package middlewares

import (
	"go-practice/helpers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Authenticate(context *gin.Context) {
	token := context.GetHeader("Authorization")

	if token == "" {
		// Abort the request and return an error response - no other handlers will be executed
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized.",
		})
		return
	}

	userId, err := helpers.VerifyJWTToken(token)

	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized.",
		})
		return
	}

	context.Set("userId", userId)
	context.Next()

}
