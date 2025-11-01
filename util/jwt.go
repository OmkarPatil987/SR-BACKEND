package util

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4" // ← ADD THIS IMPORT
	"github.com/sirupsen/logrus"
)

var jwtSecret []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-secret-key-change-this-in-production"
		logrus.Warn("JWT_SECRET not set, using default (NOT RECOMMENDED FOR PRODUCTION)")
	}
	jwtSecret = []byte(secret)
}

// GenerateToken generates JWT token for user
func GenerateToken(userID int, uuid string, userType int, pincode string) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["id"] = userID
	claims["uuid"] = uuid
	claims["user_type"] = userType
	claims["pincode"] = pincode
	claims["exp"] = time.Now().Add(time.Hour * 12).Unix()
	claims["iat"] = time.Now().Unix()

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// ValidateToken validates JWT token
func ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid token signing method")
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}

// ValidateTokenForResetPassword validates token and returns user ID
func ValidateTokenForResetPassword(tokenString string) (int, error) {
	logrus.Infof("JWT Secret: %v", string(jwtSecret))

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})
	if err != nil {
		return 0, fmt.Errorf("token parse error: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if idFloat, ok := claims["id"].(float64); ok {
			return int(idFloat), nil
		}
		return 0, fmt.Errorf("user ID not found in token claims")
	}

	return 0, errors.New("invalid token")
}

// GetUserIDFromToken extracts user ID from token
func GetUserIDFromToken(token *jwt.Token) (int, error) {
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if idFloat, ok := claims["id"].(float64); ok {
			return int(idFloat), nil
		}
		return 0, fmt.Errorf("user ID not found in token claims")
	}
	return 0, errors.New("invalid token")
}

// GetUserUUIDFromToken extracts user UUID from token
func GetUserUUIDFromToken(token *jwt.Token) (string, error) {
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if uuid, ok := claims["uuid"].(string); ok {
			return uuid, nil
		}
		return "", fmt.Errorf("uuid not found in token claims")
	}
	return "", errors.New("invalid token")
}

// GetUserTypeFromToken extracts user type from token
func GetUserTypeFromToken(token *jwt.Token) (int, error) {
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if userTypeFloat, ok := claims["user_type"].(float64); ok {
			return int(userTypeFloat), nil
		}
		return 0, fmt.Errorf("user_type not found in token claims")
	}
	return 0, errors.New("invalid token")
}

// GetPincodeFromToken extracts pincode from token
func GetPincodeFromToken(token *jwt.Token) (string, error) {
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if pincode, ok := claims["pincode"].(string); ok {
			return pincode, nil
		}
		return "", fmt.Errorf("pincode not found in token claims")
	}
	return "", errors.New("invalid token")
}

// IsTokenExpired checks if token is expired
func IsTokenExpired(token *jwt.Token) bool {
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			return time.Unix(int64(exp), 0).Before(time.Now())
		}
	}
	return true
}

// RefreshToken generates new token with same claims but extended expiry
func RefreshToken(oldTokenString string) (string, error) {
	token, err := ValidateToken(oldTokenString)
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token")
	}

	userID := int(claims["id"].(float64))
	uuid := claims["uuid"].(string)
	userType := int(claims["user_type"].(float64))
	pincode := claims["pincode"].(string)

	return GenerateToken(userID, uuid, userType, pincode)
}
