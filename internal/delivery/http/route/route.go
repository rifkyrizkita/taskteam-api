package route

import (
	"github.com/gin-gonic/gin"
	"github.com/rifkyrizkita/taskteam-api/internal/delivery/http/handler"
)

type Route struct {
	App         *gin.Engine
	UserHandler *handler.UserHandler
}

func NewRoute(app *gin.Engine, userHandler *handler.UserHandler) *Route {
	return &Route{
		App:         app,
		UserHandler: userHandler,
	}
}

func (r *Route) Setup() {
	v1 := r.App.Group("/api/v1")
	r.registerPublicEndpoints(v1)
	r.registerPrivateEndpoints(v1)
}

func (r *Route) registerPublicEndpoints(v1 *gin.RouterGroup) {
	r.App.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
	user := v1.Group("/users")
	{
		user.POST("/register", r.UserHandler.Register)
	}
}

func (r *Route) registerPrivateEndpoints(v1 *gin.RouterGroup) {
	// TODO: Implement private endpoints with authentication middleware
}
