package router

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-contrib/cors"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	SetupRouter().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	require.Equal(t, 200, w.Code)
	require.JSONEq(t, `{"status":"ok"}`, w.Body.String())
}

func TestCORS(t *testing.T) {
	local := corsConfig(nil)
	require.NoError(t, local.Validate())
	for _, origin := range []string{"http://localhost:5173", "https://127.0.0.1:443"} {
		require.True(t, local.AllowOriginFunc(origin))
	}
	for _, origin := range []string{"http://localhost:80@evil.test", "http://localhost.example", "https://example.org"} {
		require.False(t, local.AllowOriginFunc(origin))
	}
	explicit := corsConfig([]string{"https://example.org"})
	require.True(t, explicit.AllowOriginFunc("https://example.org"))
	require.False(t, explicit.AllowOriginFunc("https://example.org:444"))
	require.False(t, explicit.AllowOriginFunc("http://localhost:5173"))
	require.True(t, explicit.AllowCredentials)
	wildcard := corsConfig([]string{"*"})
	require.True(t, wildcard.AllowAllOrigins)
	require.False(t, wildcard.AllowCredentials)
	require.NotNil(t, cors.New(wildcard))
}
