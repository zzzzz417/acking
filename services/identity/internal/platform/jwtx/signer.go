package jwtx

import (
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/zzzz417/acking/services/pkg/utils"
)

// minRSAKeyBits is the smallest RSA modulus accepted for RS256 signing.
const minRSAKeyBits = 2048

// Signer issues RS256 access tokens and publishes the matching public key.
// It is safe for concurrent use because it holds only immutable key material.
type Signer struct {
	key    *rsa.PrivateKey
	keyID  string
	issuer string
}

// NewSignerFromFile reads a PEM-encoded RSA private key from path and creates a Signer.
// The key may use PKCS #1 or PKCS #8 encoding and must be at least 2048 bits.
func NewSignerFromFile(path string, issuer string) (*Signer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read private key file: %w", err)
	}
	key, err := parseRSAPrivateKey(data)
	if err != nil {
		return nil, err
	}
	return NewSigner(key, issuer)
}

// NewSigner creates a Signer for key and issuer.
// key must be non-nil and at least 2048 bits; issuer must be non-empty.
// The key ID is derived from the public key, so every instance sharing a key publishes the same ID.
func NewSigner(key *rsa.PrivateKey, issuer string) (*Signer, error) {
	if key == nil {
		return nil, errors.New("private key is nil")
	}
	if key.N.BitLen() < minRSAKeyBits {
		return nil, fmt.Errorf("rsa key is %d bits, need at least %d", key.N.BitLen(), minRSAKeyBits)
	}
	if issuer == "" {
		return nil, errors.New("issuer is empty")
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("marshal public key: %w", err)
	}
	sum := sha256.Sum256(der)
	return &Signer{
		key:    key,
		keyID:  base64.RawURLEncoding.EncodeToString(sum[:16]),
		issuer: issuer,
	}, nil
}

// SignAccessToken returns a compact RS256 JWT for subject and audience that expires after ttl.
// The token carries iss, sub, aud, iat, nbf, exp, and a random jti, and its header carries kid.
func (s *Signer) SignAccessToken(subject string, audience string, ttl time.Duration) (string, error) {
	jti, err := utils.RandToken(16)
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Subject:   subject,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		ID:        jti,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.keyID
	return token.SignedString(s.key)
}

// VerifyAccessToken validates tokenString against this Signer's RS256 public key, issuer,
// expiration, and not-before claims, returning the subject and first audience.
// Tokens signed with any other algorithm or key, or missing a subject or audience, are rejected.
func (s *Signer) VerifyAccessToken(tokenString string) (string, string, error) {
	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(tok *jwt.Token) (any, error) {
			return &s.key.PublicKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		if err == nil {
			err = errors.New("token is not valid")
		}
		return "", "", err
	}
	if claims.Subject == "" || len(claims.Audience) == 0 {
		return "", "", errors.New("token missing subject or audience")
	}
	return claims.Subject, claims.Audience[0], nil
}

// JWK is the JSON Web Key representation of one RSA signing public key.
type JWK struct {
	// Kty is the key type, always RSA.
	Kty string `json:"kty"`
	// Use is the intended key use, always sig.
	Use string `json:"use"`
	// Alg is the signing algorithm, always RS256.
	Alg string `json:"alg"`
	// Kid matches the kid header of tokens signed by this key.
	Kid string `json:"kid"`
	// N is the base64url-encoded RSA modulus.
	N string `json:"n"`
	// E is the base64url-encoded RSA public exponent.
	E string `json:"e"`
}

// JWKS is a JSON Web Key Set that resource servers use to verify access tokens.
type JWKS struct {
	// Keys lists the currently published signing keys.
	Keys []JWK `json:"keys"`
}

// JWKS returns the key set containing the Signer's public key.
func (s *Signer) JWKS() JWKS {
	pub := s.key.PublicKey
	return JWKS{Keys: []JWK{{
		Kty: "RSA",
		Use: "sig",
		Alg: jwt.SigningMethodRS256.Alg(),
		Kid: s.keyID,
		N:   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}}}
}

// parseRSAPrivateKey decodes the first PEM block in data as a PKCS #1 or PKCS #8 RSA private key.
func parseRSAPrivateKey(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("private key file contains no PEM block")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not an RSA key")
	}
	return key, nil
}
