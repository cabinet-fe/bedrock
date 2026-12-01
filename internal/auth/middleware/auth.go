package middleware

import (
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	authservice "bedrock/internal/auth/service"
	"bedrock/internal/pkg"
)

const (
	ctxUserID       = "user_id"
	ctxUsername     = "username"
	ctxIsSuperAdmin = "is_super_admin"
	ctxIsPAT        = "is_pat"
	ctxPATScopes    = "pat_scopes"
)

var ErrPATWrongScope = errors.New("token scope insufficient")

// PATValidator validates personal access tokens without importing the resource package
// (implemented by resource PATService; wired in cmd/server).
type PATValidator interface {
	ValidateBearer(raw string) (userID uint, scopes []string, err error)
}

// AuthWithPAT accepts JWT or PAT (br_*) under Authorization: Bearer.
// File downloads also accept ?token= : an <a href> cannot set Authorization.
func AuthWithPAT(authSvc *authservice.AuthService, patSvc PATValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerCredential(c)
		if !ok {
			return
		}

		if patSvc != nil && strings.HasPrefix(raw, "br_") {
			userID, scopes, err := patSvc.ValidateBearer(raw)
			if err != nil {
				pkg.Error(c, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			user, err := authSvc.GetByID(userID)
			if err != nil || user == nil || !user.IsActive {
				pkg.Error(c, http.StatusUnauthorized, "用户不存在或已被禁用")
				return
			}
			c.Set(ctxUserID, user.ID)
			c.Set(ctxUsername, user.Username)
			c.Set(ctxIsSuperAdmin, user.IsSuperAdmin)
			c.Set(ctxIsPAT, true)
			c.Set(ctxPATScopes, scopes)
			c.Next()
			return
		}

		claims, err := authSvc.ParseToken(raw)
		if err != nil {
			pkg.Error(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		user, err := authSvc.GetByID(claims.UserID)
		if err != nil || user == nil || !user.IsActive {
			pkg.Error(c, http.StatusUnauthorized, "用户不存在或已被禁用")
			return
		}

		c.Set(ctxUserID, claims.UserID)
		c.Set(ctxUsername, claims.Username)
		c.Set(ctxIsSuperAdmin, user.IsSuperAdmin)
		c.Set(ctxIsPAT, false)
		c.Next()
	}
}

// bearerCredential reads Authorization: Bearer, or ?token= on file-download GETs.
func bearerCredential(c *gin.Context) (string, bool) {
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || strings.TrimSpace(parts[1]) == "" {
			pkg.Error(c, http.StatusUnauthorized, "invalid authorization header")
			return "", false
		}
		return strings.TrimSpace(parts[1]), true
	}
	if token := strings.TrimSpace(c.Query("token")); token != "" && allowsDownloadQueryToken(c) {
		return token, true
	}
	pkg.Error(c, http.StatusUnauthorized, "missing authorization header")
	return "", false
}

func allowsDownloadQueryToken(c *gin.Context) bool {
	if c.Request == nil || c.Request.Method != http.MethodGet {
		return false
	}
	path := c.Request.URL.Path
	return strings.HasSuffix(path, "/artifact") ||
		strings.HasSuffix(path, "/download") ||
		strings.HasSuffix(path, "/package") ||
		strings.HasSuffix(path, "/export-zip")
}

// AuthChatCompletions accepts JWT/PAT or a loopback harness token (opencode
// → ChatProxy). The harness path sets user_id=0 and skips chat persistence.
func AuthChatCompletions(authSvc *authservice.AuthService, patSvc PATValidator, harnessToken string) gin.HandlerFunc {
	jwtOrPAT := AuthWithPAT(authSvc, patSvc)
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && harnessToken != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
				raw := parts[1]
				if strings.HasPrefix(raw, "br_harness_") {
					if isLoopbackRequest(c) && subtle.ConstantTimeCompare([]byte(raw), []byte(harnessToken)) == 1 {
						c.Set(ctxUserID, uint(0))
						c.Set(ctxUsername, "")
						c.Set(ctxIsSuperAdmin, false)
						c.Set(ctxIsPAT, false)
						c.Next()
						return
					}
					pkg.Error(c, http.StatusUnauthorized, "invalid or expired token")
					return
				}
			}
		}
		jwtOrPAT(c)
	}
}

func isLoopbackRequest(c *gin.Context) bool {
	host := requestRemoteHost(c)
	if host == "" {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func requestRemoteHost(c *gin.Context) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr))
	if err != nil {
		return strings.TrimSpace(c.Request.RemoteAddr)
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	}
	return host
}

func GetUserID(c *gin.Context) uint {
	v, ok := c.Get(ctxUserID)
	if !ok {
		return 0
	}
	if id, ok := v.(uint); ok {
		return id
	}
	return 0
}

func GetUsername(c *gin.Context) string {
	v, ok := c.Get(ctxUsername)
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func IsSuperAdmin(c *gin.Context) bool {
	v, ok := c.Get(ctxIsSuperAdmin)
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}

func IsPAT(c *gin.Context) bool {
	v, ok := c.Get(ctxIsPAT)
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}

func PATScopes(c *gin.Context) []string {
	v, ok := c.Get(ctxPATScopes)
	if !ok {
		return nil
	}
	scopes, _ := v.([]string)
	return scopes
}

func RequirePATScope(c *gin.Context, required string) error {
	if slices.Contains(PATScopes(c), required) {
		return nil
	}
	return ErrPATWrongScope
}
