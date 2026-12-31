package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"finvera-be/internal/config"
	"finvera-be/internal/dto"
	"finvera-be/internal/service"
	"finvera-be/pkg/blacklist"
	"finvera-be/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	authService service.AuthService
	cfg         *config.Config
}

func NewAuthHandler(authService service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authService, cfg}
}

// Register godoc
// @Summary      Registrasi user baru
// @Description  Membuat akun user baru dengan username, email, dan password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "Data registrasi"
// @Success      201   {object}  dto.Response
// @Failure      400   {object}  dto.Response
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}

	user, err := h.authService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse("User registered successfully", gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	}))
}

// Login godoc
// @Summary      Login user
// @Description  Autentikasi user dan mendapatkan JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Kredensial login"
// @Success      200   {object}  dto.Response
// @Failure      400   {object}  dto.Response
// @Failure      401   {object}  dto.Response
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}

	token, err := h.authService.Login(req.Username, req.Password, h.cfg)
	if err != nil {
		// Always return 401 for invalid credentials — don't expose whether user exists
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("invalid credentials"))
		return
	}

	isSecure := h.cfg.IsProduction()
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("finvera_token", token, int(utils.AccessTokenDuration.Seconds()), "/", "", isSecure, true)

	c.JSON(http.StatusOK, dto.SuccessResponse("Login successful", gin.H{
		"token": token,
	}))
}

// Logout godoc
// @Summary      Logout user
// @Description  Client-side logout — instructs client to discard the JWT token
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200   {object}  dto.Response
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var tokenString string

	// Try reading token from cookie or header for revoking
	if cookieToken, err := c.Cookie("finvera_token"); err == nil && cookieToken != "" {
		tokenString = cookieToken
	} else {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}
	}

	if tokenString != "" {
		// Verify signature before blacklisting so unauthenticated callers cannot pollute the blacklist
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(h.cfg.JWTSecret), nil
		})
		if err == nil && token != nil && token.Valid {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				if exp, ok := claims["exp"].(float64); ok {
					expTime := time.Unix(int64(exp), 0)
					if expTime.After(time.Now()) {
						blacklist.Add(tokenString, expTime)
					}
				}
			}
		}
	}

	// Clear cookie
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("finvera_token", "", -1, "/", "", h.cfg.IsProduction(), true)

	c.JSON(http.StatusOK, dto.SuccessResponse("Logout successful", nil))
}
