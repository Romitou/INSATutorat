package middlewares

import (
	"net/http"
	"os"

	"github.com/gin-contrib/sessions"
	gormsessions "github.com/gin-contrib/sessions/gorm"
	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/database"
)

func SessionHandler() gin.HandlerFunc {
	store := gormsessions.NewStore(database.Get(), true, []byte(os.Getenv("SESSIONS_KEY")))

	opts := sessions.Options{
		Path:     "/",
		Domain:   os.Getenv("DOMAIN"),
		MaxAge:   60 * 60 * 24 * 90, // 3 months
		Secure:   os.Getenv("HTTP_SECURE") != "false",
		HttpOnly: true,
		// Lax : le cookie n'est pas envoyé sur les requêtes cross-site non sûres (POST, etc.)
		SameSite: http.SameSiteLaxMode,
	}

	if os.Getenv("DEV_MODE") == "true" {
		opts.Domain = ""
		opts.Secure = false
	}

	store.Options(opts)

	return sessions.Sessions("insa_tutorat_session", store)
}
