package apperror

import "net/http"

const (
	InvalidRequest   = "INVALID_REQUEST"
	ValidationFailed = "VALIDATION_FAILED"
	InternalError    = "INTERNAL_ERROR"
	NotFound         = "NOT_FOUND"

	// Vehicle location
	VehicleLocationNotFound = "VEHICLE_LOCATION_NOT_FOUND"

	// Geofence
	GeofenceNotFound = "GEOFENCE_NOT_FOUND"
)

var codeMap = map[string]int{
	InvalidRequest:   http.StatusBadRequest,
	ValidationFailed: http.StatusBadRequest,
	InternalError:    http.StatusInternalServerError,
	NotFound:         http.StatusNotFound,

	VehicleLocationNotFound: http.StatusNotFound,

	GeofenceNotFound: http.StatusNotFound,
}

func HTTPStatus(bizCode string) int {
	if code, ok := codeMap[bizCode]; ok {
		return code
	}
	return http.StatusInternalServerError
}
