package services

import (
	"errors"
	"os"
	"smart-contract-api/models"
	"smart-contract-api/utils/config"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func RegisterUser(name, email, password string) (*models.User, error) {
	var existingUser models.User
	if err := config.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("email already registered")
	}

	walletAddress, privateKeyHex, err := GenerateCustodialWallet()
	if err != nil {
		return nil, err
	}

	newUser := models.User{
		Name:          name,
		Email:         email,
		Password:      password,
		Role:          "user",
		WalletAddress: walletAddress,
		PrivateKey:    privateKeyHex,
	}

	if err := config.DB.Create(&newUser).Error; err != nil {
		return nil, err
	}

	return &newUser, nil
}

func LoginUser(email, password string) (string, *models.User, error) {
	var foundUser models.User

	if err := config.DB.Where("email = ?", email).First(&foundUser).Error; err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	if foundUser.Password != password {
		return "", nil, errors.New("invalid email or password")
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &models.JWTClaims{
		UserID:        foundUser.ID,
		Role:          foundUser.Role,
		WalletAddress: foundUser.WalletAddress,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	jwtSecretKey := []byte(os.Getenv("JWT_SECRET"))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", nil, errors.New("failed to generate token")
	}

	return tokenString, &foundUser, nil
}
