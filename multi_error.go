// SPDX-License-Identifier: EUPL-1.2

package edim

import (
	"strings"
)

// MultiError is a custom error type that holds multiple errors.
type MultiError struct {
	Errors []error
}

// Error implements the error interface for MultiError.
func (m *MultiError) Error() string {
	errorMessages := make([]string, 0, len(m.Errors))
	for _, err := range m.Errors {
		errorMessages = append(errorMessages, err.Error())
	}

	return strings.Join(errorMessages, "; ")
}

// Add adds a new error to the MultiError.
func (m *MultiError) Add(err error) {
	m.Errors = append(m.Errors, err)
}
