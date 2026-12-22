package apierrors

import (
	"net/http"
)

var BadRequest = PublicError{
	HttpCode:  http.StatusBadRequest,
	ErrorCode: "BAD_REQUEST",
	Help:      "An error in the format of your query or in the format of the data is present. The query has not been processed.",
}

var CrossOriginRequest = PublicError{
	HttpCode:  http.StatusForbidden,
	ErrorCode: "CROSS_ORIGIN_REQUEST",
	Help:      "Cross-origin state-changing requests are not allowed.",
}

var Unauthorized = PublicError{
	HttpCode:  http.StatusUnauthorized,
	ErrorCode: "UNAUTHORIZED",
	Help:      "The use of this endpoint requires authentication. No valid authentication data was provided with your request.",
}

var Forbidden = PublicError{
	HttpCode:  http.StatusForbidden,
	ErrorCode: "FORBIDDEN",
	Help:      "The use of this endpoint is forbidden. You do not have the required permissions to access this resource.",
}

var NotFound = PublicError{
	HttpCode:  http.StatusNotFound,
	ErrorCode: "NOT_FOUND",
	Help:      "The requested resource could not be found.",
}

var InvalidJson = PublicError{
	HttpCode:  http.StatusBadRequest,
	ErrorCode: "INVALID_JSON",
	Help:      "The JSON provided in the request body is invalid.",
}

var NoCampaignAvailability = PublicError{
	HttpCode:  http.StatusBadRequest,
	ErrorCode: "NO_CAMPAIGN_AVAILABILITY",
	Help:      "You have not set your availability for this campaign.",
}

var EmailNotRegistered = PublicError{
	HttpCode:  http.StatusBadRequest,
	ErrorCode: "EMAIL_NOT_REGISTERED",
	Help:      "The email address provided is not registered.",
}

var ResourceInUse = PublicError{
	HttpCode:  http.StatusConflict,
	ErrorCode: "RESOURCE_IN_USE",
	Help:      "This resource is referenced elsewhere and cannot be deleted.",
}

var AlreadyAnonymized = PublicError{
	HttpCode:  http.StatusConflict,
	ErrorCode: "ALREADY_ANONYMIZED",
	Help:      "This user account has already been anonymized.",
}

var RegistrationClosed = PublicError{
	HttpCode:  http.StatusForbidden,
	ErrorCode: "REGISTRATION_CLOSED",
	Help:      "Registrations for this campaign are closed.",
}

var InvalidDuration = PublicError{
	HttpCode:  http.StatusBadRequest,
	ErrorCode: "INVALID_DURATION",
	Help:      "The end date must be after the start date, and the duration must not exceed 90 minutes.",
}
