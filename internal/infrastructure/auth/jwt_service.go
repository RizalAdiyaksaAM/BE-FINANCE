package auth

import (
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type jwtService struct {
	secretKey string
	expiry    int64
}

func NewJWTService(secretKey string, expiry int64) domain.TokenService {
	return &jwtService{
		secretKey: secretKey,
		expiry:    expiry,
	}
}

func (s *jwtService) GenerateToken(user *domain.User, role string, companyID uuid.UUID, authUUID string) (string, int64, error) {
	exp := time.Now().Unix() + s.expiry
	claims := jwt.MapClaims{
		"user_id":    user.ID.String(),
		"auth_uuid":  authUUID,
		"role":       role,
		"company_id": companyID.String(),
		"exp":        exp,
		"iat":        time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", 0, err
	}
	return signed, exp, nil
}

func (s *jwtService) ParseTokenClaims(tokenString string) (uuid.UUID, string, string, uuid.UUID, error) {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	token, err := parser.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrUnauthorized
		}
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return uuid.Nil, "", "", uuid.Nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", "", uuid.Nil, domain.ErrUnauthorized
	}

	userIDStr, _ := claims["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, "", "", uuid.Nil, domain.ErrUnauthorized
	}

	authUUID, _ := claims["auth_uuid"].(string)
	role, _ := claims["role"].(string)
	companyIDStr, _ := claims["company_id"].(string)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return uuid.Nil, "", "", uuid.Nil, domain.ErrUnauthorized
	}

	return userID, authUUID, role, companyID, nil
}
