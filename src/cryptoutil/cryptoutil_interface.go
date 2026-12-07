package cryptoutil

import "time"

type ITokenEncDec interface {
	FromToken(token string, kvs map[string]string) (map[string]string, error)
	ToToken(kvs map[string]string, expiresAt ...time.Time) (string, error)
}
