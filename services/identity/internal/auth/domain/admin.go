package domain

import "time"

// AdminUserSummary is the non-sensitive user data returned by administration endpoints.
type AdminUserSummary struct {
	// ID is the user's unique identifier.
	ID int64 `json:"id,string"`
	// Email is the user's verified address.
	Email string `json:"email"`
	// UserName is the user's display name.
	UserName string `json:"user_name"`
	// Status is 1 for active and 2 for disabled.
	Status int8 `json:"status"`
	// Role is 1 for root admin, 2 for regular user, and 3 for admin.
	Role int8 `json:"role"`
	// CreatedAt is when the account was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when the account was last changed.
	UpdatedAt time.Time `json:"updated_at"`
}

// AdminUserPage contains one page of users and the total count matching the filters.
type AdminUserPage struct {
	// Items contains the users in this page.
	Items []AdminUserSummary `json:"items"`
	// Page is the one-based page number.
	Page int `json:"page"`
	// PageSize is the maximum number of users in this page.
	PageSize int `json:"page_size"`
	// Total is the number of users matching the filters.
	Total int64 `json:"total"`
}

// AdminUserFilter selects users for an administration listing.
type AdminUserFilter struct {
	// Email is a case-insensitive substring filter.
	Email string
	// Status is zero for any status, otherwise 1 or 2.
	Status int8
	// Role is zero for any role, otherwise 1, 2, or 3.
	Role int8
	// Page is the one-based page number.
	Page int
	// PageSize is the maximum number of returned records.
	PageSize int
}

// SetUserRoleRequest is the JSON body for changing a user's role.
type SetUserRoleRequest struct {
	// Role is 2 for regular user or 3 for admin; root role is provisioned out of band.
	Role int8 `json:"role" binding:"required,oneof=2 3"`
}

// SetClientStatusRequest is the JSON body for enabling or disabling a client.
type SetClientStatusRequest struct {
	// Status is 1 for active or 2 for disabled.
	Status int8 `json:"status" binding:"required,oneof=1 2"`
}

// AdminClient is the non-sensitive client data returned by administration endpoints.
type AdminClient struct {
	// ID is the internal database identifier.
	ID int64 `json:"id,string"`
	// ClientID is the public identifier used by OAuth requests.
	ClientID string `json:"client_id"`
	// Status is 1 for active and 2 for disabled.
	Status int8 `json:"status"`
	// RedirectURIs lists active redirect URI registrations.
	RedirectURIs []ClientRedirectUri `json:"redirect_uris"`
	// CreatedAt is when the client was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when the client was last changed.
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateClientRequest is the JSON body for creating a client.
type CreateClientRequest struct {
	// ClientID is the unique public client identifier: 3 to 64 characters of letters, digits, '-' or '_'.
	ClientID string `json:"client_id" binding:"required,min=3,max=64"`
	// RedirectURIs lists exact callback URLs permitted for the client.
	RedirectURIs []CreateRedirectURIRequest `json:"redirect_uris" binding:"required,min=1,dive"`
}

// CreateRedirectURIRequest is one callback URL and its token lifetime settings.
type CreateRedirectURIRequest struct {
	// RedirectURI is an exact absolute HTTP(S) callback URL.
	RedirectURI string `json:"redirect_uri" binding:"required,max=256,url"`
	// AccessTokenExpireSec is the positive access-token lifetime; zero selects 600 seconds.
	AccessTokenExpireSec int64 `json:"access_token_expire_sec" binding:"gte=0,lte=86400"`
	// RefreshTokenExpireSec is the positive refresh lifetime; zero selects 604800 seconds.
	RefreshTokenExpireSec int64 `json:"refresh_token_expire_sec" binding:"gte=0,lte=31536000"`
}

// CreateClientResponse returns the client secret once at creation time.
type CreateClientResponse struct {
	// Client is the created client with active redirect URI registrations.
	Client AdminClient `json:"client"`
	// ClientSecret is shown only in this response; only its digest is persisted.
	ClientSecret string `json:"client_secret"`
}

// RotateClientSecretResponse returns the replacement secret once.
type RotateClientSecretResponse struct {
	// ClientID is the public identifier whose secret was rotated.
	ClientID string `json:"client_id"`
	// ClientSecret is shown only in this response; only its digest is persisted.
	ClientSecret string `json:"client_secret"`
}

// CreateRedirectURIRequestBody is the JSON body for adding one redirect URI to an existing client.
type CreateRedirectURIRequestBody struct {
	// RedirectURI is an exact absolute HTTP(S) callback URL.
	RedirectURI string `json:"redirect_uri" binding:"required,max=256,url"`
	// AccessTokenExpireSec is the positive access-token lifetime; zero selects 600 seconds.
	AccessTokenExpireSec int64 `json:"access_token_expire_sec" binding:"gte=0,lte=86400"`
	// RefreshTokenExpireSec is the positive refresh lifetime; zero selects 604800 seconds.
	RefreshTokenExpireSec int64 `json:"refresh_token_expire_sec" binding:"gte=0,lte=31536000"`
}

// UpdateRedirectURIRequest is the JSON body for partially updating one redirect URI registration.
// At least one field must be non-nil.
type UpdateRedirectURIRequest struct {
	// Status is 1 for active or 2 for disabled when provided.
	Status *int8 `json:"status" binding:"omitempty,oneof=1 2"`
	// AccessTokenExpireSec is the positive access-token lifetime in seconds when provided.
	AccessTokenExpireSec *int64 `json:"access_token_expire_sec" binding:"omitempty,gte=1,lte=86400"`
	// RefreshTokenExpireSec is the positive refresh-token lifetime in seconds when provided.
	RefreshTokenExpireSec *int64 `json:"refresh_token_expire_sec" binding:"omitempty,gte=1,lte=31536000"`
}

// AdminAuditFilter selects administrative audit events for a paginated listing.
type AdminAuditFilter struct {
	// ActorUserID filters by the acting administrator's ID when positive.
	ActorUserID int64
	// Action filters by exact audit action name when non-empty.
	Action string
	// Target filters by exact target identifier when non-empty.
	Target string
	// From is an optional inclusive lower bound on created_at.
	From *time.Time
	// To is an optional inclusive upper bound on created_at.
	To *time.Time
	// Page is the one-based page number.
	Page int
	// PageSize is the maximum number of returned records.
	PageSize int
}

// AdminAuditPage contains one page of audit events and the total count matching the filters.
type AdminAuditPage struct {
	// Items contains the audit records in this page, ordered newest first.
	Items []AdminAuditRecord `json:"items"`
	// Page is the one-based page number.
	Page int `json:"page"`
	// PageSize is the maximum number of records in this page.
	PageSize int `json:"page_size"`
	// Total is the total number of records matching the filters.
	Total int64 `json:"total"`
}

// AdminAuditRecord represents one sensitive administrative operation.
type AdminAuditRecord struct {
	// ID is the audit event's database identifier.
	ID int64 `json:"id,string"`
	// ActorUserID identifies the administrator who performed the operation.
	ActorUserID int64 `json:"actor_user_id,string"`
	// Action is a stable operation name such as user.disable or client.rotate_secret.
	Action string `json:"action"`
	// Target identifies the affected record without storing secrets.
	Target string `json:"target"`
	// BeforeJSON is the redacted state before the operation.
	BeforeJSON string `json:"before,omitempty"`
	// AfterJSON is the redacted state after the operation.
	AfterJSON string `json:"after,omitempty"`
	// TraceID associates the event with request logs.
	TraceID string `json:"trace_id,omitempty"`
	// CreatedAt is when the audit event was recorded.
	CreatedAt time.Time `json:"created_at"`
}
