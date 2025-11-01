package middleware

import (
	"cmrf-campmgmt-backend/util"
	"fmt"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/sirupsen/logrus"
)

// TokenAuthentication validates JWT token from Authorization header
func TokenAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from header
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			util.UnauthorizedResponse(c, "Missing authorization token")
			c.Abort()
			return
		}

		// Remove "Bearer " prefix if present
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		// Validate token
		token, err := util.ValidateToken(tokenString)
		if err != nil {
			logrus.Error("Token validation error:", err)
			util.UnauthorizedResponse(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// Check if token is expired
		if util.IsTokenExpired(token) {
			util.UnauthorizedResponse(c, "Token expired")
			c.Abort()
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			util.UnauthorizedResponse(c, "Invalid token claims")
			c.Abort()
			return
		}

		// Set user info in request headers
		c.Request.Header.Set("user_id", fmt.Sprintf("%v", claims["uuid"]))
		c.Request.Header.Set("auth_user_id", fmt.Sprintf("%v", claims["id"]))
		c.Request.Header.Set("user_type", fmt.Sprintf("%v", claims["user_type"]))

		// Optional: Set pincode if exists
		if pincode, ok := claims["pincode"].(string); ok {
			c.Request.Header.Set("pincode", pincode)
		}

		c.Next()
	}
}

// OptionalTokenAuthentication validates token if present, but doesn't block if missing
func OptionalTokenAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.Next()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		token, err := util.ValidateToken(tokenString)
		if err != nil {
			c.Next()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			c.Request.Header.Set("user_id", fmt.Sprintf("%v", claims["uuid"]))
			c.Request.Header.Set("auth_user_id", fmt.Sprintf("%v", claims["id"]))
			c.Request.Header.Set("user_type", fmt.Sprintf("%v", claims["user_type"]))
			if pincode, ok := claims["pincode"].(string); ok {
				c.Request.Header.Set("pincode", pincode)
			}
		}

		c.Next()
	}
}

// SSO Token Authentication (for your existing SSO system)
func SSOTokenAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			util.UnauthorizedResponse(c, "Unauthorized Access")
			c.Abort()
			return
		}

		authorization = strings.TrimPrefix(authorization, "Bearer ")

		tokenValidClaims, err := TokenValid(authorization)
		if err != nil {
			logrus.Error("SSO token validation error:", err)
			util.UnauthorizedResponse(c, "Invalid SSO token")
			c.Abort()
			return
		}

		logrus.Info("SSO Token Claims:", tokenValidClaims)

		ssoId := tokenValidClaims["sub"].(string)
		c.Request.Header.Set("sub_id", ssoId)
		c.Next()
	}
}

// VerifyToken validates RSA signed JWT token (for SSO)
func VerifyToken(tokenString string) (*jwt.Token, error) {
	pubKeyFileExt := "pem"
	if os.Getenv("APP_ENV") == "production" {
		pubKeyFileExt = "pub"
	}

	keyPath := fmt.Sprintf("storage/ssl/%s/jwtRSA256-public-%s.%s",
		os.Getenv("APP_ENV"),
		os.Getenv("APP_ENV"),
		pubKeyFileExt,
	)

	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		logrus.Error("Failed to read public key:", err)
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}

	logrus.Info("VerifyToken@Path:", keyPath)

	key, err := jwt.ParseRSAPublicKeyFromPEM(keyData)
	if err != nil {
		logrus.Error("Failed to parse RSA public key:", err)
		return nil, fmt.Errorf("failed to parse RSA public key: %w", err)
	}

	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	})

	if err != nil {
		return nil, err
	}

	return parsedToken, nil
}

// TokenValid validates SSO token and returns claims
func TokenValid(tokenString string) (jwt.MapClaims, error) {
	token, err := VerifyToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
