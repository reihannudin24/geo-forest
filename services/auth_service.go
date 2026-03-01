package services

import (
	"smart-contract-api/models"
	"smart-contract-api/utils/config"
)

// BlacklistToken saves a token string to the PostgreSQL token_blacklists table
func BlacklistToken(tokenString string) error {
	blacklistEntry := models.TokenBlacklist{
		Token: tokenString,
	}

	return config.DB.Create(&blacklistEntry).Error
}

// IsTokenBlacklisted checks if the token string exists in the PostgreSQL token_blacklists table
func IsTokenBlacklisted(tokenString string) bool {
	var count int64
	config.DB.Model(&models.TokenBlacklist{}).Where("token = ?", tokenString).Count(&count)
	return count > 0
}
