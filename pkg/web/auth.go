// Token comparisons: all security-sensitive comparisons use crypto/subtle or
// bcrypt (timing-safe). Token lookups go through SHA256-hashed DB queries.
// Audited for git-cone v0.12.0.
package web

import (
	"context"
	"crypto"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"charm.land/log/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/urutau-ltd/git-cone/pkg/backend"
	"github.com/urutau-ltd/git-cone/pkg/config"
	"github.com/urutau-ltd/git-cone/pkg/proto"
)

// jwtPublicKeyCache caches the parsed Ed25519 public key per SSH key path.
// Avoids reading and parsing the key file on every JWT Bearer request.
var jwtPublicKeyCache sync.Map // map[string]crypto.PublicKey

func cachedJWTPublicKey(cfg *config.Config) (crypto.PublicKey, error) {
	if v, ok := jwtPublicKeyCache.Load(cfg.SSH.KeyPath); ok {
		return v.(crypto.PublicKey), nil
	}
	kp, err := config.KeyPair(cfg)
	if err != nil {
		return nil, err
	}
	pub := kp.CryptoPublicKey()
	jwtPublicKeyCache.Store(cfg.SSH.KeyPath, pub)
	return pub, nil
}

// authenticate authenticates the user from the request. repo is the
// requested repository name, used to check bearer token audiences.
func authenticate(r *http.Request, repo string) (proto.User, error) {
	// Prefer the Authorization header
	user, err := parseAuthHdr(r, repo)
	if err != nil || user == nil {
		if errors.Is(err, ErrInvalidToken) || errors.Is(err, ErrInvalidPassword) {
			return nil, err
		}
		return nil, proto.ErrUserNotFound
	}

	return user, nil
}

// ErrInvalidPassword is returned when the password is invalid.
var ErrInvalidPassword = errors.New("invalid password")

func parseUsernamePassword(ctx context.Context, username, credential string) (proto.User, error) {
	logger := log.FromContext(ctx)
	be := backend.FromContext(ctx)

	if username != "" && credential != "" {
		user, err := be.User(ctx, username)
		if err == nil && user != nil && backend.VerifyPassword(credential, user.Password()) {
			return user, nil
		}

		// Try to authenticate using an access token in place of the password.
		user, err = be.UserByAccessToken(ctx, credential)
		if err == nil {
			return user, nil
		}

		logger.Error("invalid password or token", "username", username, "err", err)
		return nil, ErrInvalidPassword
	} else if username != "" {
		// Try to authenticate using access token as the username
		logger.Debug("trying to authenticate using access token as username", "username", username)
		user, err := be.UserByAccessToken(ctx, username)
		if err == nil {
			return user, nil
		}

		logger.Error("failed to get user", "err", err)
		return nil, ErrInvalidToken
	}

	return nil, proto.ErrUserNotFound
}

// ErrInvalidHeader is returned when the authorization header is invalid.
var ErrInvalidHeader = errors.New("invalid authorization header")

func parseAuthHdr(r *http.Request, repo string) (proto.User, error) {
	// Check for auth header
	header := r.Header.Get("Authorization")
	if header == "" {
		return nil, ErrInvalidHeader
	}

	ctx := r.Context()
	logger := log.FromContext(ctx).WithPrefix("http.auth")
	be := backend.FromContext(ctx)

	logger.Debug("authorization auth header", "header", header)

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return nil, errors.New("invalid authorization header")
	}

	switch strings.ToLower(parts[0]) {
	case "token":
		user, err := be.UserByAccessToken(ctx, parts[1])
		if err != nil {
			logger.Error("failed to get user", "err", err)
			return nil, err
		}

		return user, nil
	case "bearer":
		claims, err := parseJWT(ctx, parts[1], repo)
		if err != nil {
			return nil, err
		}

		// Find the user
		parts := strings.SplitN(claims.Subject, "#", 2)
		if len(parts) != 2 {
			logger.Error("invalid jwt subject", "subject", claims.Subject)
			return nil, errors.New("invalid jwt subject")
		}

		user, err := be.User(ctx, parts[0])
		if err != nil {
			logger.Error("failed to get user", "err", err)
			return nil, err
		}

		expectedSubject := fmt.Sprintf("%s#%d", user.Username(), user.ID())
		if expectedSubject != claims.Subject {
			logger.Error("invalid jwt subject", "subject", claims.Subject, "expected", expectedSubject)
			return nil, errors.New("invalid jwt subject")
		}

		return user, nil
	default:
		username, credential, ok := r.BasicAuth()
		if !ok {
			return nil, ErrInvalidHeader
		}

		return parseUsernamePassword(ctx, username, credential)
	}
}

// ErrInvalidToken is returned when a token is invalid.
var ErrInvalidToken = errors.New("invalid token")

// parseJWT validates a bearer token whose audience must name the requested
// repository, so the answer does not depend on whether it exists.
func parseJWT(ctx context.Context, bearer, repo string) (*jwt.RegisteredClaims, error) {
	cfg := config.FromContext(ctx)
	logger := log.FromContext(ctx).WithPrefix("http.auth")
	pub, err := cachedJWTPublicKey(cfg)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(bearer, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, errors.New("invalid signing method")
		}

		return pub, nil
	},
		jwt.WithIssuer(cfg.HTTP.PublicURL),
		jwt.WithIssuedAt(),
		jwt.WithAudience(repo),
	)
	if err != nil {
		logger.Error("failed to parse jwt", "err", err)
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !token.Valid || !ok {
		return nil, ErrInvalidToken
	}

	// Validate JWT claims before accepting.
	// Prevents not-before, issuer, and audience attacks.
	if err := validateJWTClaims(cfg, claims); err != nil {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// validateJWTClaims validates JWT claims for security.
// Prevents not-before, issuer, and audience attacks.
func validateJWTClaims(cfg *config.Config, claims *jwt.RegisteredClaims) error {
	// Validate expiration time if set
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return proto.ErrTokenExpired
	}

	// Validate not-before time if set
	if claims.NotBefore != nil && claims.NotBefore.Time.After(time.Now()) {
		return errors.New("token not yet valid")
	}

	// Validate issuer
	if claims.Issuer != cfg.HTTP.PublicURL {
		return errors.New("invalid token issuer")
	}

	// Audience is validated by jwt.WithAudience(repo) in ParseWithClaims.
	// No additional audience check is needed here.

	return nil
}
