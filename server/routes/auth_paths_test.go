package routes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func TestIntegrationAuthRejectsMissingAndInvalidBearer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("INTEGRATION_API_KEY", "test-secret")
	r := gin.New()
	r.GET("/protected", integrationAuth, func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, header := range []string{"", "Bearer wrong"} {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		if header != "" { req.Header.Set("Authorization", header) }
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized { t.Fatalf("expected 401, got %d", w.Code) }
	}
}

func TestIntegrationAuthAcceptsValidBearer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("INTEGRATION_API_KEY", "test-secret")
	r := gin.New()
	r.GET("/protected", integrationAuth, func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer test-secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK { t.Fatalf("expected 200, got %d", w.Code) }
}

func TestBrowserAuthRejectsUnauthenticatedCycleRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := cookie.NewStore([]byte("01234567890123456789012345678901"))
	r.Use(sessions.Sessions("session", store))
	InitBrowser(r.Group("/api"))

	req := httptest.NewRequest(http.MethodGet, "/api/browser/v1/cycles", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized { t.Fatalf("expected 401, got %d", w.Code) }
}

func TestIntegrationAuthConfiguredSecretRequired(t *testing.T) {
	gin.SetMode(gin.TestMode)
	old, had := os.LookupEnv("INTEGRATION_API_KEY")
	_ = os.Unsetenv("INTEGRATION_API_KEY")
	defer func() { if had { _ = os.Setenv("INTEGRATION_API_KEY", old) } else { _ = os.Unsetenv("INTEGRATION_API_KEY") } }()
	r := gin.New()
	r.GET("/protected", integrationAuth, func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized { t.Fatalf("expected 401, got %d", w.Code) }
}
