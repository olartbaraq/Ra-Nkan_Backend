package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	db "github.com/olartbaraq/spectrumshelf/db/sqlc"
	"github.com/olartbaraq/spectrumshelf/utils"
	"github.com/stretchr/testify/require"
)

// newTestServer returns a server with the user routes, connected to the test database.
// Each test works inside a transaction that is rolled back, so it leaves no rows behind
// and cannot clash with the tests in the tests folder.
func newTestServer(t *testing.T) *Server {
	t.Helper()

	config, err := utils.LoadDBConfig("..")
	require.NoError(t, err)
	config.SigningKey = "test-signing-key"

	conn, err := sql.Open(config.DBdriver, config.DBsource)
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })

	tx, err := conn.Begin()
	require.NoError(t, err)
	t.Cleanup(func() { tx.Rollback() })

	tokenManager = utils.NewJWTToken(config)

	gin.SetMode(gin.TestMode)
	server := &Server{queries: db.New(tx), router: gin.New(), config: config, config2: config}
	User{}.router(server)
	Auth{}.router(server)

	validate, ok := binding.Validator.Engine().(*validator.Validate)
	require.True(t, ok)
	require.NoError(t, validate.RegisterValidation("passwordStrength", ValidatePassword))

	return server
}

func createTestUser(t *testing.T, server *Server) db.User {
	t.Helper()

	user, err := server.queries.CreateUser(context.Background(), db.CreateUserParams{
		Lastname:       utils.RandomName(),
		Firstname:      utils.RandomName(),
		Email:          utils.RandomEmail(),
		Phone:          utils.RandomPhone(),
		Address:        "1 Test Street",
		HashedPassword: "not-a-real-hash",
	})
	require.NoError(t, err)

	return user
}

func bearerToken(t *testing.T, userID int64) string {
	t.Helper()

	token, err := tokenManager.CreateToken(userID, false, 15*time.Minute)
	require.NoError(t, err)

	return "Bearer " + token
}

func sendRequest(server *Server, method, path, authorization, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)

	return recorder
}

func TestProfileReturnsTheSignedInUser(t *testing.T) {
	server := newTestServer(t)
	user := createTestUser(t, server)

	response := sendRequest(server, http.MethodGet, "/users/profile", bearerToken(t, user.ID), "")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	var body struct {
		Data UserResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.Equal(t, user.ID, body.Data.ID)
	require.Equal(t, user.Email, body.Data.Email)
}

func TestProtectedRoutesRejectBadAuthorization(t *testing.T) {
	server := newTestServer(t)

	headers := map[string]string{
		"missing header":   "",
		"scheme only":      "Bearer",
		"token only":       "abc",
		"wrong scheme":     "Basic abc",
		"too many parts":   "Bearer abc def",
		"unreadable token": "Bearer abc",
	}

	for name, header := range headers {
		t.Run(name, func(t *testing.T) {
			response := sendRequest(server, http.MethodGet, "/users/profile", header, "")
			require.Equal(t, http.StatusUnauthorized, response.Code, response.Body.String())
		})
	}
}

func TestDeactivateDeletesOwnAccount(t *testing.T) {
	server := newTestServer(t)
	user := createTestUser(t, server)

	body := fmt.Sprintf(`{"id": %d}`, user.ID)
	response := sendRequest(server, http.MethodDelete, "/users/deactivate", bearerToken(t, user.ID), body)
	require.Equal(t, http.StatusAccepted, response.Code, response.Body.String())

	_, err := server.queries.GetUserById(context.Background(), user.ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestDeactivateRefusesAnotherAccount(t *testing.T) {
	server := newTestServer(t)
	user := createTestUser(t, server)
	other := createTestUser(t, server)

	body := fmt.Sprintf(`{"id": %d}`, other.ID)
	response := sendRequest(server, http.MethodDelete, "/users/deactivate", bearerToken(t, user.ID), body)
	require.Equal(t, http.StatusUnauthorized, response.Code, response.Body.String())

	_, err := server.queries.GetUserById(context.Background(), other.ID)
	require.NoError(t, err)
}

func TestRegisterNeverCreatesAnAdmin(t *testing.T) {
	server := newTestServer(t)
	email := utils.RandomEmail()

	body := fmt.Sprintf(`{"firstname":"Ada","lastname":"Obi","email":%q,"phone":%q,"address":"1 Test Street","password":"Passw0rd!","is_admin":true}`,
		email, utils.RandomPhone())
	response := sendRequest(server, http.MethodPost, "/auth/register", "", body)
	require.Equal(t, http.StatusCreated, response.Code, response.Body.String())

	user, err := server.queries.GetUserByEmail(context.Background(), email)
	require.NoError(t, err)
	require.False(t, user.IsAdmin)
}

func TestEmailLookupHidesPersonalDetails(t *testing.T) {
	server := newTestServer(t)
	user := createTestUser(t, server)

	response := sendRequest(server, http.MethodGet, "/users/get_email?email="+user.Email, "", "")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	var body struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.Equal(t, map[string]any{"id": float64(user.ID), "email": user.Email}, body.Data)
}
