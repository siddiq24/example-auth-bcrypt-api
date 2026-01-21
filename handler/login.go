package handler

import (
	"net/http"
	"tes-ocbc/model"
	"tes-ocbc/utils"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req model.AuthRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Message: "invalid request",
			Error:   "bad request",
		})
		return
	}

	hashedPassword, exists := model.Users[req.Email]
	if !exists {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Message: "User not found",
			Error:   "bad request",
		})
		return
	}

	if !utils.CheckPasswordHash(req.Password, hashedPassword) {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Message: "invalid credential",
			Error:   "bad request",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Message: "login successfully",
		Error:   nil,
	})

}
