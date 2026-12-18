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
