package jwtx

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestSigner(t *testing.T) *Signer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewSigner(key, "https://issuer.test")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// publicKeyFromJWK rebuilds the RSA public key exactly as a resource server would from the JWKS.
func publicKeyFromJWK(t *testing.T, k JWK) *rsa.PublicKey {
	t.Helper()
	n, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		t.Fatal(err)
	}
	e, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		t.Fatal(err)
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
}

func TestSignAccessTokenVerifiesWithJWKS(t *testing.T) {
	s := newTestSigner(t)
	raw, err := s.SignAccessToken("42", "client-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	set := s.JWKS()
	if len(set.Keys) != 1 {
		t.Fatalf("want 1 key, got %d", len(set.Keys))
	}
	pub := publicKeyFromJWK(t, set.Keys[0])

	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) {
		if tok.Header["kid"] != set.Keys[0].Kid {
			t.Errorf("kid header %v does not match JWKS kid %s", tok.Header["kid"], set.Keys[0].Kid)
		}
		return pub, nil
	},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer("https://issuer.test"),
		jwt.WithAudience("client-a"),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		t.Fatalf("token did not verify: %v", err)
	}
	if claims.Subject != "42" || claims.ID == "" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestSignAccessTokenRejectsOtherAudience(t *testing.T) {
	s := newTestSigner(t)
	raw, err := s.SignAccessToken("42", "client-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	pub := publicKeyFromJWK(t, s.JWKS().Keys[0])
	_, err = jwt.Parse(raw, func(*jwt.Token) (any, error) { return pub, nil }, jwt.WithAudience("client-b"))
	if err == nil {
		t.Fatal("token for client-a verified for client-b")
	}
}

func TestNewSignerRejectsWeakKey(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewSigner(key, "iss"); err == nil {
		t.Fatal("1024-bit key accepted")
	}
}

func TestVerifyAccessToken(t *testing.T) {
	s := newTestSigner(t)
	raw, err := s.SignAccessToken("42", "client-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	sub, aud, err := s.VerifyAccessToken(raw)
	if err != nil {
		t.Fatalf("VerifyAccessToken failed: %v", err)
	}
	if sub != "42" || aud != "client-a" {
		t.Fatalf("want sub=42 aud=client-a, got sub=%s aud=%s", sub, aud)
	}

	other := newTestSigner(t)
	if _, _, err := other.VerifyAccessToken(raw); err == nil {
		t.Fatal("token verified under different key")
	}

	expired, err := s.SignAccessToken("42", "client-a", -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.VerifyAccessToken(expired); err == nil {
		t.Fatal("expired token verified")
	}
}
