package ega

import (
	"net/http"
)

// Bad Request Error
var (
	ErrBadRequest = Error{
		Code:           "EKG40000",
		Message:        "bad request",
		HTTPStatusCode: http.StatusBadRequest,
	}
	ErrEmailAlreadyExists = Error{
		Code:           "EKG40001",
		Message:        "email already exists",
		HTTPStatusCode: http.StatusBadRequest,
	}
	ErrDuplicateIdentity = Error{
		Code:           "EKG40002",
		Message:        "duplicate identity",
		HTTPStatusCode: http.StatusBadRequest,
	}
)

// Unauthorized Error
var (
	ErrUnauthorized = Error{
		Code:           "EKG40100",
		Message:        "unauthorized",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrInvalidEmailOrPassword = Error{
		Code:           "EKG40101",
		Message:        "invalid email or password",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrResourceNotOwned = Error{
		Code:           "EKG40102",
		Message:        "resource not owned",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrInvalidVerifyToken = Error{
		Code:           "EKG40103",
		Message:        "invalid verify token",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrVerifyTokenExpired = Error{
		Code:           "EKG40104",
		Message:        "verify token expired",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrVerifyTokenUsed = Error{
		Code:           "EKG40105",
		Message:        "verify token already used",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrForgotPasswordTokenExpired = Error{
		Code:           "EKG40106",
		Message:        "forgot password token expired",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrForgotPasswordTokenUsed = Error{
		Code:           "EKG40107",
		Message:        "forgot password already used",
		HTTPStatusCode: http.StatusUnauthorized,
	}
	ErrUnverifiedUser = Error{
		Code:           "EKG40108",
		Message:        "unverified user",
		HTTPStatusCode: http.StatusUnauthorized,
	}
)

var (
	ErrForbidden = Error{
		Code:           "EKG40300",
		Message:        "forbidden",
		HTTPStatusCode: http.StatusForbidden,
	}
	ErrInsufficientPermission = Error{
		Code:           "EKG40301",
		Message:        "insufficient permission",
		HTTPStatusCode: http.StatusForbidden,
	}
	ErrLastOwnerRemovalNotAllowed = Error{
		Code:           "EKG40302",
		Message:        "last owner removal not allowed",
		HTTPStatusCode: http.StatusForbidden,
	}
	ErrLastOwnerRoleChangeNotAllowed = Error{
		Code:           "EKG40303",
		Message:        "last owner role change not allowed",
		HTTPStatusCode: http.StatusForbidden,
	}
)

var (
	ErrNotFound = Error{
		Code:           "EKG40400",
		Message:        "not found",
		HTTPStatusCode: http.StatusNotFound,
	}
	ErrUserInviteNotFound = Error{
		Code:           "EKG40402",
		Message:        "user invite not found",
		HTTPStatusCode: http.StatusNotFound,
	}
)

var (
	ErrConflict = Error{
		Code:           "EKG40900",
		Message:        "conflict",
		HTTPStatusCode: http.StatusConflict,
	}
	ErrUserHasAcceptedInvite = Error{
		Code:           "EKG40001",
		Message:        "user has accepted the invite",
		HTTPStatusCode: http.StatusConflict,
	}
	ErrUserHasBeenInvited = Error{
		Code:           "EKG40002",
		Message:        "user has been invited",
		HTTPStatusCode: http.StatusConflict,
	}
	ErrUserAlreadyBelongsToOrg = Error{
		Code:           "EKG40003",
		Message:        "user already belongs to the organization",
		HTTPStatusCode: http.StatusConflict,
	}
)

var (
	ErrGone = Error{
		Code:           "EKG41000",
		Message:        "gone",
		HTTPStatusCode: http.StatusGone,
	}
	ErrUserInviteExpired = Error{
		Code:           "EKG41001",
		Message:        "user invite expired",
		HTTPStatusCode: http.StatusGone,
	}
)

var (
	ErrTooManyRequests = Error{
		Code:           "EKG42900",
		Message:        "too many requests",
		HTTPStatusCode: http.StatusTooManyRequests,
	}
)
