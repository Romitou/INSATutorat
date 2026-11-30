package middlewares

import (
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/apierrors"
)

// CsrfHandler protège contre les attaques CSRF en rejetant les requêtes non sûres
// (POST, PATCH, PUT, DELETE…) émises depuis une origine autre que celle de l'application.
// Même logique que http.CrossOriginProtection (Go 1.25) : on s'appuie sur Sec-Fetch-Site,
// puis sur Origin pour les navigateurs plus anciens. Les requêtes sans aucun de ces
// en-têtes ne proviennent pas d'un navigateur et ne sont donc pas exposées au CSRF.
func CsrfHandler() gin.HandlerFunc {
	trustedOrigin := normalizeOrigin(os.Getenv("BASE_URL"))

	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		origin := c.GetHeader("Origin")
		if trustedOrigin != "" && normalizeOrigin(origin) == trustedOrigin {
			c.Next()
			return
		}

		switch c.GetHeader("Sec-Fetch-Site") {
		case "same-origin", "none":
			c.Next()
			return
		case "":
			// pas de Sec-Fetch-Site : on se rabat sur Origin
		default: // same-site, cross-site
			rejectCrossOrigin(c)
			return
		}

		if origin == "" {
			c.Next()
			return
		}

		if parsed, err := url.Parse(origin); err == nil && parsed.Host == c.Request.Host {
			c.Next()
			return
		}

		rejectCrossOrigin(c)
	}
}

func rejectCrossOrigin(c *gin.Context) {
	_ = c.Error(apierrors.CrossOriginRequest)
	c.Abort()
}

// normalizeOrigin ne garde que "scheme://host[:port]" en minuscules.
func normalizeOrigin(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host)
}
