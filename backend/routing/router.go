package routing

import (
	"aura/database"
	routes_auth "aura/routing/auth"
	routes_base "aura/routing/base"
	"aura/routing/middleware"
	"aura/web"
	"context"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
)

// OnboardingComplete can be set by main to perform:
// - validation preflight
// - DB init
// - cron start
// - router swap
var OnboardingComplete func()

// ensure finalize only runs once
var onboardingFinalizeOnce sync.Once

func NewRouter() *chi.Mux {
	// Create a new router
	r := chi.NewRouter()

	// Configure the router with middlewares
	middleware.Configure(r)

	// Initialize Token Auth
	// The secret is stored in the database, which isn't open yet when the first router is created.
	// The routes are created again once it is.
	if database.Client != nil {
		// A failure is written by GetTokenAuthSecret
		if secret, Err := routes_auth.GetTokenAuthSecret(); Err.Message == "" {
			routes_auth.SetTokenAuth(jwtauth.New("HS256", []byte(secret), nil))
		}
	}

	// Initialize OIDC (no-op if disabled). Bounded timeout so a slow/unreachable IdP can't hang
	// router (re)creation - if discovery fails, OIDC login is simply left unavailable (InitOIDC logs why).
	oidcCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	_ = routes_auth.InitOIDC(oidcCtx)
	cancel()

	// Add the routes to the router
	AddRoutes(r)

	// Other routes show the web UI when it's built, unknown API routes return a JSON response
	r.NotFound(web.Handler(routes_base.NotFound))
	r.MethodNotAllowed(routes_base.MethodNotAllowed)

	return r
}
