package controllers

import (
	"net/http"
	"smart-contract-api/dto"
	"smart-contract-api/services"

	"github.com/gin-gonic/gin"
)

func RegisterController(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := services.RegisterUser(req.Name, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.RegisterResponse{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		WalletAddress: user.WalletAddress,
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully, wallet created!",
		"data":    resp,
	})
}

func LoginController(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, user, err := services.LoginUser(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"data": dto.LoginResponse{
			Token: token,
			User: dto.RegisterResponse{
				ID:            user.ID,
				Name:          user.Name,
				Email:         user.Email,
				WalletAddress: user.WalletAddress,
			},
		},
	})
}

func LogoutController(c *gin.Context) {
	tokenString, exists := c.Get("tokenString")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No token found in request"})
		return
	}

	tokenStr := tokenString.(string)

	err := services.BlacklistToken(tokenStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful, token revoked",
	})
}
