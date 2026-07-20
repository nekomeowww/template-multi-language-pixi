package main

import (
	"fmt"

	"github.com/nekomeowww/template-multi-language-pixi/internal/echo"
)

func main() {
	response := echo.NewResponse("Hello from Go")
	fmt.Println(response.GetMessage())
}
