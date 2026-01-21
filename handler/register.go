package handler

import (
	"net/http"
	"tes-ocbc/model"
	"tes-ocbc/utils"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req = model.AuthRequest{}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Message: "invalid request",
			Error:   "bad request",
		})
		return
	}

	if _, exists := model.Users[req.Email]; exists {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Message: "user already exists",
			Error:   "bad request",
		})
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Success: false,
			Message: "failed to hash password",
			Error:   "internal server error",
		})
		return
	}

	model.Users[req.Email] = hashedPassword

	c.JSON(http.StatusCreated, model.Response{
		Success: true,
		Message: "Register Successfully",
		Error:   nil,
	})
}
