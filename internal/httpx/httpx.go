package httpx

import (
	inbound "github.com/starleapstudio/ai-devops/internal/adapters/inbound/httpx"
)

type ErrorBody = inbound.ErrorBody

var (
	JSON       = inbound.JSON
	Error      = inbound.Error
	DecodeJSON = inbound.DecodeJSON
)
