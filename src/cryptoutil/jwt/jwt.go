package jwt

import (
	"errors"
	"strconv"
	"time"

	jwtpkg "github.com/golang-jwt/jwt/v5"
)

var (
	ErrEmptySecret = errors.New("JWT secret must not be empty")
	ErrBadClaim    = errors.New("incorrect JWT claim")
)

type Claims struct {
	jwtpkg.RegisteredClaims
	UID  string `json:"uid"`
	User string `json:"user"`
	Role string `json:"role"`
}

type JWTEncDec struct {
	secret []byte
}

func NewJWTEncDec(secret string) *JWTEncDec {
	return &JWTEncDec{secret: []byte(secret)}
}

func (ed *JWTEncDec) FromToken(token string, kvs map[string]string) (map[string]string, error) {
	if len(ed.secret) == 0 {
		return nil, ErrEmptySecret
	}

	claims := &Claims{}
	parsed, err := jwtpkg.ParseWithClaims(
		token,
		claims,
		func(*jwtpkg.Token) (interface{}, error) {
			return ed.secret, nil
		},
		jwtpkg.WithValidMethods([]string{jwtpkg.SigningMethodHS256.Alg()}),
		jwtpkg.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if !parsed.Valid {
		return nil, jwtpkg.ErrTokenInvalidClaims
	}

	for key := range kvs {
		var value string
		switch key {
		case "uid":
			value = claims.UID
		case "user":
			value = claims.User
		case "role":
			value = claims.Role
		case "expire":
			if claims.ExpiresAt == nil {
				return nil, ErrBadClaim
			}
			value = strconv.FormatInt(claims.ExpiresAt.Unix(), 10)
		default:
			return nil, ErrBadClaim
		}
		kvs[key] = value
	}
	return kvs, nil
}

func (ed *JWTEncDec) ToToken(kvs map[string]string, expiresAt ...time.Time) (string, error) {
	if len(ed.secret) == 0 {
		return "", ErrEmptySecret
	}

	claims := &Claims{
		UID:  kvs["uid"],
		User: kvs["user"],
		Role: kvs["role"],
	}

	var expiry time.Time
	if len(expiresAt) > 0 {
		expiry = expiresAt[0]
	} else if expireText := kvs["expire"]; expireText != "" {
		unix, err := strconv.ParseInt(expireText, 10, 64)
		if err != nil {
			return "", err
		}
		expiry = time.Unix(unix, 0)
	}
	if expiry.IsZero() {
		return "", ErrBadClaim
	}
	claims.ExpiresAt = jwtpkg.NewNumericDate(expiry)

	token := jwtpkg.NewWithClaims(jwtpkg.SigningMethodHS256, claims)
	return token.SignedString(ed.secret)
}
