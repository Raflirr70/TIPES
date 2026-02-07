package routes

import (
	"github.com/gin-gonic/gin"
)

func MainRoute(r *gin.Engine) {
	AirplaneRoute(r)
	FlightRoute(r)
	AuthRoute(r)
}
