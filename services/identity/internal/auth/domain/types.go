package domain

// SendRegisterVerifyCodeRequest is the JSON body for requesting a verification email.
type SendRegisterVerifyCodeRequest struct {
	// Identifier identifies the destination and verification record; binding requires a valid address.
	Identifier string `json:"identifier" binding:"required"`
	// IdentifierType ... one of email
	IdentifierType string `json:"identifier_type" binding:"required"`
}

// SendRegisterVerifyCodeResponse is an empty placeholder for verification-send response data.
type SendRegisterVerifyCodeResponse struct {
}

// RegisterRequest is the JSON body for email-based user registration.
// Binding requires all fields and validates Email, without additional length constraints.
type RegisterRequest struct {
	// Identifier identifies the destination and verification record; binding requires a valid address.
	Identifier string `json:"identifier" binding:"required"`
	// IdentifierType ... one of email
	IdentifierType string `json:"identifier_type" binding:"required"`
	// Password is the plaintext password passed to password hashing.
	Password string `json:"password" binding:"required"`
	// VerifyCode is matched against the outstanding verification record for Email.
	VerifyCode string `json:"verify_code" binding:"required"`
	// UserName is the display name persisted for the new user.
	UserName string `json:"user_name" binding:"required"`
}

// RegisterResponse is an empty placeholder for registration response data.
type RegisterResponse struct {
}

// LoginWithPasswordRequest is the JSON body for password login from the central login frontend.
type LoginWithPasswordRequest struct {
	// Identifier identifies the destination and verification record; binding requires a valid address.
	Identifier string `json:"identifier" binding:"required"`
	// IdentifierType ... one of email
	IdentifierType string `json:"identifier_type" binding:"required"`
	// Password is the plaintext password passed to password hashing.
	Password string `json:"password" binding:"required"`

	// ClientID is the public identifier of the client that started the login.
	ClientID string `json:"client_id" binding:"required"`
	// RedirectURI must exactly match an active redirect URI registered for ClientID.
	RedirectURI string `json:"redirect_uri" binding:"required"`
}

// LoginWithSessionRequest starts a login using the session cookie without asking for a password.
type LoginWithSessionRequest struct {
	// ClientID is the public identifier of the client that started the login.
	ClientID string `json:"client_id" binding:"required"`
	// RedirectURI must exactly match an active redirect URI registered for ClientID.
	RedirectURI string `json:"redirect_uri" binding:"required"`
}

// LoginWithPasswordResponse is the response data the login frontend uses to redirect back to the client.
type LoginWithPasswordResponse struct {
	// AuthCode is the one-time authorization code to append to RedirectURI.
	AuthCode string `json:"auth_code"`
	// RedirectURI echoes the validated redirect URI.
	RedirectURI string `json:"redirect_uri"`
}

// ExchangeAuthCodeRequest is the JSON body a client backend sends to redeem an authorization code.
type ExchangeAuthCodeRequest struct {
	// AuthCode is the one-time code received on the redirect.
	AuthCode string `json:"auth_code" binding:"required"`
	// ClientID is the public client identifier; it must match the client the code was issued to.
	ClientID string `json:"client_id" binding:"required"`
	// ClientSecret is the client's shared secret.
	ClientSecret string `json:"client_secret" binding:"required"`
	// RedirectURI must equal the redirect URI used at login.
	RedirectURI string `json:"redirect_uri" binding:"required"`
}

// ExchangeAuthCodeResponse carries the tokens issued for a redeemed authorization code.
type ExchangeAuthCodeResponse struct {
	// AccessToken is the RS256-signed JWT access token.
	AccessToken string `json:"access_token"`
	// TokenType is always Bearer.
	TokenType string `json:"token_type"`
	// ExpiresIn is the access-token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// RefreshToken is the opaque refresh token.
	RefreshToken string `json:"refresh_token"`
	// RefreshExpiresIn is the refresh-token lifetime in seconds.
	RefreshExpiresIn int64 `json:"refresh_expires_in"`
	// UserID is the authenticated user's ID, encoded as a JSON string to keep 64-bit precision.
	UserID int64 `json:"user_id,string"`
}

// RefreshAccessTokenRequest is the JSON body a client backend sends to obtain a new access token.
type RefreshAccessTokenRequest struct {
	// ClientID is the public client identifier; it must match the client the token was issued to.
	ClientID string `json:"client_id" binding:"required"`
	// ClientSecret is the client's shared secret.
	ClientSecret string `json:"client_secret" binding:"required"`
	// RefreshToken is the opaque refresh token issued by the code exchange.
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshAccessTokenResponse carries a newly issued access token.
// The refresh token is not rotated and stays valid until its original expiry.
type RefreshAccessTokenResponse struct {
	// AccessToken is the RS256-signed JWT access token.
	AccessToken string `json:"access_token"`
	// TokenType is always Bearer.
	TokenType string `json:"token_type"`
	// ExpiresIn is the access-token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
}
