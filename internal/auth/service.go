package auth

import (
    "errors"
    "time"
    "github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("xxxxx")

type Claims struct {
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

type AuthService struct{}

func NewAuthService() *AuthService {
    return &AuthService{}
}

// Generate JWT Token
// *AuthService -> pointer to memory
// why? pointer to memory 
// func (receiver Type) MethodName(params) returns { ... }
func (s *AuthService) GenerateToken(username, role string, duration time.Duration) (string, error) {
    claims := &Claims{
        Username: username,
        Role: role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtKey)
}

// Validate JWT Token
func (s *AuthService) ValidateToken(tokenStr string) (*Claims, error) {
    claims := &Claims{}
    token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
        return jwtKey, nil
    })
    if err != nil || !token.Valid {
        return nil, errors.New("invalid token")
    }
    return claims, nil
}
