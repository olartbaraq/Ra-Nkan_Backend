package all_test

import (
	"log"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/olartbaraq/spectrumshelf/utils"
	"github.com/stretchr/testify/assert"
)

type Params struct {
	userID  int64
	isAdmin bool
}

var tokenManager *utils.JWTToken

var DbConfig *utils.Config

func TestCreateToken(t *testing.T) {

	DbConfig, err := utils.LoadDBConfig("..")
	if err != nil {
		log.Fatal("Could not load env config", err)
	}

	userToken := Params{
		userID:  1,
		isAdmin: false,
	}

	tokenManager = utils.NewJWTToken(DbConfig)

	token, err := tokenManager.CreateToken(userToken.userID, userToken.isAdmin, DbConfig.AccessTokenExpiresIn)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestVerifyToken(t *testing.T) {

	DbConfig, err := utils.LoadDBConfig("..")
	if err != nil {
		log.Fatal("Could not load env config", err)
	}

	userToken := Params{
		userID:  10,
		isAdmin: true,
	}
	tokenManager = utils.NewJWTToken(DbConfig)

	token, err := tokenManager.CreateToken(userToken.userID, userToken.isAdmin, DbConfig.AccessTokenExpiresIn)

	if err != nil {
		t.Fatalf("Error generating token: %v", err)
		return
	}

	claimToken, role, err := tokenManager.VerifyToken(token)
	assert.NoError(t, err)
	assert.Equal(t, role, "admin")
	assert.NotEmpty(t, claimToken)
	assert.NotZero(t, claimToken)
	assert.Equal(t, claimToken, userToken.userID)
}

func TestTokenExpiresAfterItsLifetime(t *testing.T) {
	manager := utils.NewJWTToken(&utils.Config{SigningKey: "test-signing-key"})

	token, err := manager.CreateToken(1, false, 15*time.Minute)
	assert.NoError(t, err)

	claims := jwt.MapClaims{}
	_, _, err = jwt.NewParser().ParseUnverified(token, claims)
	assert.NoError(t, err)

	expiresAt := time.Unix(int64(claims["expires_at"].(float64)), 0)
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), expiresAt, 5*time.Second)

	expired, err := manager.CreateToken(1, false, -time.Minute)
	assert.NoError(t, err)

	_, _, err = manager.VerifyToken(expired)
	assert.EqualError(t, err, "token has expired")
}
