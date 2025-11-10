package support

import "net/http"

// This panic handler will be used when no other panic handler is registered, it just panics again
type PlaceholderPanicHandler struct{}

func NewPlaceholderPanicHandler() *PlaceholderPanicHandler {
	return &PlaceholderPanicHandler{}
}

func (p *PlaceholderPanicHandler) HandlePanic(res http.ResponseWriter, req *http.Request, err any) {
	panic(err)
}
