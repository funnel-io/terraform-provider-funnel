package funnel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func isSuccessStatus(code int) bool {
	return code >= 200 && code < 300
}

// extractErrorMessage extracts and formats the error message from an error object.
// It handles both string and map[string]any types for the "error" field.
func extractErrorMessage(errorObj map[string]any) string {
	errorValue, exists := errorObj["error"]
	if !exists {
		return ""
	}

	switch v := errorValue.(type) {
	case string:
		return v
	case map[string]any:
		// Fallback to JSON representation
		if jsonBytes, err := json.Marshal(v); err == nil {
			return string(jsonBytes)
		}
		return fmt.Sprintf("%v", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// HandleHTTPError processes HTTP response errors and returns an appropriate APIError.
func HandleHTTPError(resp *http.Response, bodyBytes []byte) error {
	if isSuccessStatus(resp.StatusCode) {
		return nil
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return APIError{StatusCode: resp.StatusCode, Message: "Unauthorized"}
	case http.StatusForbidden:
		return parseErrorMessage(resp.StatusCode, bodyBytes, "Forbidden")
	case http.StatusNotFound:
		return APIError{StatusCode: resp.StatusCode, Message: "Not Found"}
	case http.StatusTooManyRequests:
		return APIError{StatusCode: resp.StatusCode, Message: "Too Many Requests"}
	case http.StatusBadRequest:
		return parseErrorMessage(resp.StatusCode, bodyBytes, "Bad Request")
	default:
		return parseGenericError(resp.StatusCode, bodyBytes)
	}
}

// parseErrorMessage uses the "error" field of the response as the message, or fallback if there is none.
func parseErrorMessage(statusCode int, bodyBytes []byte, fallback string) error {
	var errorObj map[string]any
	if err := json.Unmarshal(bodyBytes, &errorObj); err == nil {
		if errMsg := extractErrorMessage(errorObj); errMsg != "" {
			return APIError{StatusCode: statusCode, Message: errMsg, Details: errorObj}
		}
	}
	return APIError{StatusCode: statusCode, Message: fallback}
}

// parseGenericError attempts to extract error details from a non-success response.
func parseGenericError(statusCode int, bodyBytes []byte) error {
	var errorObj map[string]any
	if err := json.Unmarshal(bodyBytes, &errorObj); err == nil {
		return APIError{StatusCode: statusCode, Message: fmt.Sprintf("Request failed with status: %d", statusCode), Details: errorObj}
	}
	return APIError{StatusCode: statusCode, Message: fmt.Sprintf("Request failed with status: %d", statusCode), Details: string(bodyBytes)}
}

// HandleDeleteError processes HTTP response errors for DELETE operations.
// DELETE operations have slightly different success criteria (404 is treated as success).
func HandleDeleteError(resp *http.Response, bodyBytes []byte) error {
	// 404 is considered success for delete operations (already deleted)
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}

	if isSuccessStatus(resp.StatusCode) {
		return nil
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return fmt.Errorf("Unauthorized")
	case http.StatusTooManyRequests:
		return fmt.Errorf("too many requests")
	case http.StatusBadRequest:
		var errorObj map[string]any
		if err := json.Unmarshal(bodyBytes, &errorObj); err == nil {
			if errMsg := extractErrorMessage(errorObj); errMsg != "" {
				return fmt.Errorf("%s", errMsg)
			}
		}
		return fmt.Errorf("bad request")
	default:
		return fmt.Errorf("delete failed with status: %d", resp.StatusCode)
	}
}

// IsNotFound reports whether err is an API 404, e.g. an entity deleted outside Terraform.
func IsNotFound(err error) bool {
	var apiErr APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
