package component

import (
	"hudson-newey/2web/src/models"
)

// ComponentErrors collects the compiler errors of a single compilation unit.
//
// Note that adding an error here does not register it with the global
// document error registry. Reporting errors globally is an explicit step
// performed by the pipeline when compiling a page, so that fragment errors
// can be propagated to the importing page without being reported twice.
type ComponentErrors struct {
	Errors []*models.Error
}

func (model *ComponentErrors) AddError(err *models.Error) {
	model.Errors = append(model.Errors, err)
}

// MergeErrors appends all errors of another compilation unit to this one.
// Used when a page (or fragment) imports a fragment so that the errors of the
// imported fragment are attributed to the importing unit.
func (model *ComponentErrors) MergeErrors(other *ComponentErrors) {
	model.Errors = append(model.Errors, other.Errors...)
}

func (model *ComponentErrors) IsErrorFree() bool {
	return len(model.Errors) == 0
}
