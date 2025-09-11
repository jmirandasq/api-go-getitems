package domain

import (
	"testing"
)

func TestAppError_Error(t *testing.T) {
	// Arrange
	appErr := &AppError{
		Type:    ErrTypeProductNotFound,
		Message: "Product not found",
		Code:    404,
		Details: "Product ID: 123",
	}

	// Act
	errorString := appErr.Error()

	// Assert
	expected := "[PRODUCT_NOT_FOUND] Product not found"
	if errorString != expected {
		t.Errorf("Expected error string '%s', got '%s'", expected, errorString)
	}
}

func TestNewMultipleProductsNotFoundError(t *testing.T) {
	// Arrange
	notFoundIDs := []string{"123", "456", "789"}

	// Act
	err := NewMultipleProductsNotFoundError(notFoundIDs)

	// Assert
	if err.Type != ErrTypeProductNotFound {
		t.Errorf("Expected error type %s, got %s", ErrTypeProductNotFound, err.Type)
	}

	if err.Code != 404 {
		t.Errorf("Expected status code 404, got %d", err.Code)
	}

	expectedMessage := "Products not found: [123 456 789]"
	if err.Message != expectedMessage {
		t.Errorf("Expected message '%s', got '%s'", expectedMessage, err.Message)
	}

	expectedDetails := "missing_ids: [123 456 789]"
	if err.Details != expectedDetails {
		t.Errorf("Expected details '%s', got '%s'", expectedDetails, err.Details)
	}
}

func TestAppError_WithDetails(t *testing.T) {
	// Arrange
	originalErr := &AppError{
		Type:    ErrTypeInvalidProductID,
		Message: "Invalid product ID",
		Code:    400,
	}

	// Act
	newErr := originalErr.WithDetails("Additional context information")

	// Assert
	if newErr.Details != "Additional context information" {
		t.Errorf("Expected details to be set, got '%s'", newErr.Details)
	}

	// Verificar que el error original no fue modificado
	if originalErr.Details != "" {
		t.Error("Original error should not be modified")
	}

	// Verificar que otros campos se copiaron correctamente
	if newErr.Type != originalErr.Type {
		t.Error("Error type should be copied")
	}
	if newErr.Message != originalErr.Message {
		t.Error("Error message should be copied")
	}
	if newErr.Code != originalErr.Code {
		t.Error("Error code should be copied")
	}
}

func TestAppError_WithContext(t *testing.T) {
	// Arrange
	originalErr := &AppError{
		Type:    ErrTypeStorageError,
		Message: "Storage operation failed",
		Code:    500,
	}

	// Act
	newErr := originalErr.WithContext("repository:get_products")

	// Assert
	if newErr.Details != "repository:get_products" {
		t.Errorf("Expected context to be set, got '%s'", newErr.Details)
	}

	// Verificar que el error original no fue modificado
	if originalErr.Details != "" {
		t.Error("Original error should not be modified")
	}
}

func TestAppError_WithContext_WithExistingDetails(t *testing.T) {
	// Arrange
	originalErr := &AppError{
		Type:    ErrTypeStorageError,
		Message: "Storage operation failed",
		Code:    500,
		Details: "file_path: /path/to/file",
	}

	// Act
	newErr := originalErr.WithContext("repository:get_products")

	// Assert
	expected := "repository:get_products | file_path: /path/to/file"
	if newErr.Details != expected {
		t.Errorf("Expected combined details '%s', got '%s'", expected, newErr.Details)
	}

	// Verificar que el error original no fue modificado
	if originalErr.Details != "file_path: /path/to/file" {
		t.Error("Original error should not be modified")
	}
}

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      *AppError
		wantType ErrorType
		wantCode int
	}{
		{
			name:     "ErrEmptyProductIDs",
			err:      ErrEmptyProductIDs,
			wantType: ErrTypeEmptyRequest,
			wantCode: 400,
		},
		{
			name:     "ErrInvalidProductID",
			err:      ErrInvalidProductID,
			wantType: ErrTypeInvalidProductID,
			wantCode: 400,
		},
		{
			name:     "ErrProductFileNotFound",
			err:      ErrProductFileNotFound,
			wantType: ErrTypeStorageError,
			wantCode: 500,
		},
		{
			name:     "ErrProductFileCorrupted",
			err:      ErrProductFileCorrupted,
			wantType: ErrTypeStorageError,
			wantCode: 500,
		},
		{
			name:     "ErrInvalidJSONFormat",
			err:      ErrInvalidJSONFormat,
			wantType: ErrTypeInvalidJSON,
			wantCode: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Type != tt.wantType {
				t.Errorf("Expected error type %s, got %s", tt.wantType, tt.err.Type)
			}
			if tt.err.Code != tt.wantCode {
				t.Errorf("Expected status code %d, got %d", tt.wantCode, tt.err.Code)
			}
			if tt.err.Message == "" {
				t.Error("Expected non-empty error message")
			}
		})
	}
}

func TestErrorType_Constants(t *testing.T) {
	// Verificar que todas las constantes están definidas correctamente
	expectedTypes := []ErrorType{
		ErrTypeProductNotFound,
		ErrTypeInvalidProductID,
		ErrTypeEmptyRequest,
		ErrTypeStorageError,
		ErrTypeInvalidJSON,
	}

	for _, errorType := range expectedTypes {
		if string(errorType) == "" {
			t.Errorf("Error type constant should not be empty: %v", errorType)
		}
	}

	// Verificar que son diferentes entre sí
	typeMap := make(map[ErrorType]bool)
	for _, errorType := range expectedTypes {
		if typeMap[errorType] {
			t.Errorf("Duplicate error type found: %s", errorType)
		}
		typeMap[errorType] = true
	}
}