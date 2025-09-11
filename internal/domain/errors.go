package domain

import "fmt"

// ErrorType define los tipos de errores de la aplicación para categorización
type ErrorType string

const (
	ErrTypeProductNotFound  ErrorType = "PRODUCT_NOT_FOUND"
	ErrTypeInvalidProductID ErrorType = "INVALID_PRODUCT_ID"
	ErrTypeEmptyRequest     ErrorType = "EMPTY_REQUEST"
	ErrTypeStorageError     ErrorType = "STORAGE_ERROR"
	ErrTypeInvalidJSON      ErrorType = "INVALID_JSON"
)

// AppError estructura de error customizada para la aplicación
// Implementa la interfaz error y proporciona información estructurada
type AppError struct {
	Type    ErrorType `json:"type"`
	Message string    `json:"message"`
	Code    int       `json:"code"`
	Details string    `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

var (
	ErrEmptyProductIDs = &AppError{
		Type:    ErrTypeEmptyRequest,
		Message: "Request body is empty",
		Code:    400,
	}

	ErrInvalidProductID = &AppError{
		Type:    ErrTypeInvalidProductID,
		Message: "Invalid product ID format",
		Code:    400,
	}
	ErrProductFileNotFound = &AppError{
		Type:    ErrTypeStorageError,
		Message: "File not found",
		Code:    500,
	}
	ErrProductFileCorrupted = &AppError{
		Type:    ErrTypeStorageError,
		Message: "File is corrupted or unreadable",
		Code:    500,
	}
	ErrInvalidJSONFormat = &AppError{
		Type:    ErrTypeInvalidJSON,
		Message: "Invalid JSON format",
		Code:    400,
	}
)

// NewMultipleProductsNotFoundError crea un error cuando algunos productos no se encuentran
// Incluye la lista de IDs faltantes para debugging
func NewMultipleProductsNotFoundError(notFoundIDs []string) *AppError {
	return &AppError{
		Type:    ErrTypeProductNotFound,
		Message: fmt.Sprintf("Products not found: %v", notFoundIDs),
		Code:    404,
		Details: fmt.Sprintf("missing_ids: %v", notFoundIDs),
	}
}

// WithDetails agrega detalles adicionales al error sin modificar el original
func (e *AppError) WithDetails(details string) *AppError {
	newErr := *e
	newErr.Details = details
	return &newErr
}

// WithContext agrega contexto de dónde ocurrió el error para tracing
func (e *AppError) WithContext(ctx string) *AppError {
	newErr := *e
	if newErr.Details != "" {
		newErr.Details = fmt.Sprintf("%s | %s", ctx, newErr.Details)
	} else {
		newErr.Details = ctx
	}
	return &newErr
}
