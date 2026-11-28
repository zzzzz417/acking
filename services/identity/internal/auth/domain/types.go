package authDomain

type SendEmailVerifyCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type SendEmailVerifyCodeResponse struct {
}
