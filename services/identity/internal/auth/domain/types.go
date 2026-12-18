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

// LoginWithCodeRequest is the JSON body for verification-code login from the central login frontend.
type LoginWithCodeRequest struct {
	// Identifier identifies the account and verification record.
	Identifier string `json:"identifier" binding:"required"`
	// IdentifierType selects the verification channel; currently only "email" is supported.
	IdentifierType string `json:"identifier_type" binding:"required"`
	// VerifyCode is the one-time verification code sent to Identifier.
	VerifyCode string `json:"verify_code" binding:"required"`
	// ClientID is the public identifier of the client that started the login.
	ClientID string `json:"client_id" binding:"required"`
	// RedirectURI must exactly match an active redirect URI registered for ClientID.
	RedirectURI string `json:"redirect_uri" binding:"required"`
}

// ResetPasswordRequest is the JSON body for resetting a forgotten password with a verification code.
type ResetPasswordRequest struct {
	// Identifier identifies the account and verification record.
	Identifier string `json:"identifier" binding:"required"`
	// IdentifierType selects the verification channel; currently only "email" is supported.
	IdentifierType string `json:"identifier_type" binding:"required"`
	// VerifyCode is the one-time verification code sent to Identifier.
	VerifyCode string `json:"verify_code" binding:"required"`
	// NewPassword is the replacement plaintext password, constrained to 8 to 72 bytes.
	NewPassword string `json:"new_password" binding:"required"`
}

// UpdateProfileRequest is the JSON body for updating the authenticated user's profile.
type UpdateProfileRequest struct {
	// UserName is the replacement display name (1 to 32 runes after trimming whitespace).
	UserName string `json:"user_name" binding:"required"`
}

// ChangePasswordRequest is the JSON body for changing the authenticated user's password.
type ChangePasswordRequest struct {
	// OldPassword is the caller's current plaintext password.
	OldPassword string `json:"old_password" binding:"required"`
	// NewPassword is the replacement plaintext password, constrained to 8 to 72 bytes.
	NewPassword string `json:"new_password" binding:"required"`
}

// SendChangeEmailCodeRequest is the JSON body for requesting an email-change verification code.
type SendChangeEmailCodeRequest struct {
	// NewEmail is the destination email address to verify.
	NewEmail string `json:"new_email" binding:"required"`
}

// ChangeEmailRequest is the JSON body for replacing the authenticated user's email address.
type ChangeEmailRequest struct {
	// Password is the caller's current plaintext password for re-authentication.
	Password string `json:"password" binding:"required"`
	// NewEmail is the verified replacement email address.
	NewEmail string `json:"new_email" binding:"required"`
	// VerifyCode is the one-time verification code sent to NewEmail.
	VerifyCode string `json:"verify_code" binding:"required"`
}

// RevokeTokenRequest is the JSON body a client backend sends to revoke one refresh token.
type RevokeTokenRequest struct {
	// ClientID is the public client identifier that owns RefreshToken.
	ClientID string `json:"client_id" binding:"required"`
	// ClientSecret is the client's shared secret.
	ClientSecret string `json:"client_secret" binding:"required"`
	// RefreshToken is the opaque refresh token to revoke.
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// UserInfoResponse carries the non-sensitive user profile returned for a valid bearer access token.
type UserInfoResponse struct {
	// ID is the user's unique identifier, encoded as a JSON string to preserve 64-bit precision.
	ID int64 `json:"id,string"`
	// Email is the user's verified email address.
	Email string `json:"email"`
	// UserName is the user's display name.
	UserName string `json:"user_name"`
	// Status is 1 for active and 2 for disabled.
	Status int8 `json:"status"`
	// Role is 1 for root admin, 2 for regular user, and 3 for admin.
	Role int8 `json:"role"`
}
