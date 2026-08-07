package auth

import (
	"crypto/sha256"
	"errors"
	"strconv"
	"time"

	"aidanwoods.dev/go-paseto"
)

var implicit = []byte("bb-bingo-brawlers-auth-v1")

type Claims struct {
	UserID      int64
	Username    string
	IsSuperuser bool
	ExpiresAt   time.Time
}

type Manager struct {
	key paseto.V4SymmetricKey
	ttl time.Duration
}

func NewManager(secret string, ttl time.Duration) *Manager {
	sum := sha256.Sum256([]byte(secret))
	key, err := paseto.V4SymmetricKeyFromBytes(sum[:])
	if err != nil {
		panic(err)
	}

	return &Manager{key: key, ttl: ttl}
}

func (m *Manager) Issue(userID int64, username string, isSuperuser bool) (string, error) {
	now := time.Now()

	token := paseto.NewToken()
	token.SetSubject(strconv.FormatInt(userID, 10))
	token.Set("username", username)
	token.Set("superuser", isSuperuser)
	token.SetIssuedAt(now)
	token.SetExpiration(now.Add(m.ttl))

	return token.V4Encrypt(m.key, implicit), nil
}

func (m *Manager) Verify(tokenStr string) (Claims, error) {
	var claims Claims

	token, err := paseto.NewParser().ParseV4Local(m.key, tokenStr, implicit)
	if err != nil {
		return claims, errors.New("invalid token")
	}

	sub, err := token.GetSubject()
	if err != nil {
		return claims, errors.New("invalid token")
	}

	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return claims, errors.New("invalid token")
	}

	exp, err := token.GetExpiration()
	if err != nil {
		return claims, errors.New("invalid token")
	}

	_ = token.Get("username", &claims.Username)
	_ = token.Get("superuser", &claims.IsSuperuser)

	claims.UserID = userID
	claims.ExpiresAt = exp

	return claims, nil
}
