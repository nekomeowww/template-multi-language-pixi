package echo

import (
	"strings"

	templatev1 "github.com/nekomeowww/template-multi-language-pixi/apis/sdk/go/template/v1"
)

func NewResponse(message string) *templatev1.EchoResponse {
	return &templatev1.EchoResponse{Message: strings.TrimSpace(message)}
}
