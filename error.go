package ega

type Error struct {
	Code string

	// The HTTP status code is always available, even when used for Message Queue errors
	// This design decision can be changed in the future if needed.
	HTTPStatusCode int
	Message        string
}

func (e Error) Error() string {
	return e.Message
}
