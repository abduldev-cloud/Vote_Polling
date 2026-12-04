package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"realtime-polling/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailExists = errors.New("email already registered")
var ErrInvalidCredentials = errors.New("invalid email or password")

type AuthService struct {
	users     *mongo.Collection
	jwtSecret []byte
}

func NewAuthService(users *mongo.Collection, secret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: []byte(secret),
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	name, email, password string,
) (*models.User, error) {

	if len(password) > 72 {
		return nil, errors.New("password cannot exceed 72 bytes")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("password hashing failed: %w", err)
	}

	user := models.User{
		ID:           bson.NewObjectID(),
		Name:         strings.TrimSpace(name),
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now().UTC(),
	}

	_, err = s.users.InsertOne(ctx, user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, ErrEmailExists
		}
		return nil, fmt.Errorf("user registration failed: %w", err)
	}

	return &user, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*models.User, string, error) {

	var user models.User

	email = strings.ToLower(strings.TrimSpace(email))

	err := s.users.FindOne(
		ctx,
		bson.M{"email": email},
	).Decode(&user)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", fmt.Errorf("user lookup failed: %w", err)
	}

	if bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	) != nil {
		return nil, "", ErrInvalidCredentials
	}

	claims := jwt.RegisteredClaims{
		Subject:   user.ID.Hex(),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("token generation failed: %w", err)
	}

	return &user, tokenString, nil
}

func (s *AuthService) GetUserByID(
	ctx context.Context,
	userID bson.ObjectID,
) (*models.User, error) {

	var user models.User

	err := s.users.FindOne(
		ctx,
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
