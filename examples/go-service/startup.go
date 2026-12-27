package main

// startupError says why the service cannot start, what to do and where to read more.
type startupError struct {
	cause, fix, url string
}

func (e *startupError) Error() string { return "" }

// explain maps a startup error to its cause, fix and docs page.
func explain(err error) *startupError { return &startupError{} }
