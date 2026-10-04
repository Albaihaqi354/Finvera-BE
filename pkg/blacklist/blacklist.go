package blacklist

import (
	"log"
	"sync"
	"time"

	"finvera-be/internal/database"
	"finvera-be/internal/models"
)

var cache sync.Map // token (string) -> expiresAt (time.Time)

func init() {
	go func() {
		for {
			time.Sleep(1 * time.Hour)
			Cleanup()
		}
	}()
}

// Add adds a token to the blacklist with its expiration time
func Add(token string, exp time.Time) {
	cache.Store(token, exp)
	if database.DB == nil {
		return
	}
	item := models.JWTBlacklist{
		Token:     token,
		ExpiresAt: exp,
	}
	if err := database.DB.Create(&item).Error; err != nil {
		log.Printf("Failed to add token to blacklist: %v", err)
	}
}

// IsBlacklisted checks if a token is in the blacklist and not expired
func IsBlacklisted(token string) bool {
	// Fast path: check in-memory cache
	if val, ok := cache.Load(token); ok {
		exp, ok := val.(time.Time)
		if ok {
			if time.Now().After(exp) {
				cache.Delete(token)
				if database.DB != nil {
					database.DB.Delete(&models.JWTBlacklist{}, "token = ?", token)
				}
				return false
			}
			return true
		}
	}

	if database.DB == nil {
		return false
	}

	// Slow path: check database (for blacklisted tokens added before server restart)
	var item models.JWTBlacklist
	if err := database.DB.First(&item, "token = ?", token).Error; err != nil {
		return false
	}

	if time.Now().After(item.ExpiresAt) {
		database.DB.Delete(&item)
		return false
	}

	// Store in cache for subsequent checks
	cache.Store(token, item.ExpiresAt)
	return true
}

// Cleanup removes expired tokens from DB and cache
func Cleanup() {
	now := time.Now()
	cache.Range(func(key, value interface{}) bool {
		if exp, ok := value.(time.Time); ok && now.After(exp) {
			cache.Delete(key)
		}
		return true
	})

	if database.DB == nil {
		return
	}
	database.DB.Where("expires_at < ?", now).Delete(&models.JWTBlacklist{})
}

