package httpx

import (
	pkghttpx "github.com/starleapstudio/ai-devops/pkg/httpx"
)

type ErrorBody = pkghttpx.ErrorBody

var (
	JSON       = pkghttpx.JSON
	Error      = pkghttpx.Error
	WriteErr   = pkghttpx.WriteErr
	DecodeJSON = pkghttpx.DecodeJSON
)
