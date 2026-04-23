package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rifkyrizkita/taskteam-api/internal/dto"
	"github.com/rifkyrizkita/taskteam-api/internal/service"
	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	UserService service.UserService
	Log         *logrus.Logger
}

func NewUserHandler(userService service.UserService, log *logrus.Logger) *UserHandler {
	return &UserHandler{
		UserService: userService,
		Log:         log,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Log.Errorf("Error binding JSON: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   http.StatusText(http.StatusBadRequest),
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	res, err := h.UserService.Register(c.Request.Context(), req)
	if err != nil {
		h.Log.Errorf("Error registering user: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   http.StatusText(http.StatusInternalServerError),
			Message: "Something went wrong",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Data:    res,
		Message: fmt.Sprintf("%s registered successfully", res.Username),
	})
}
