package llm

import (
	"errors"
)

var (
	ErrInvalidStatusCode = errors.New("recieved non 200 status code from upstream LLM API")
)
