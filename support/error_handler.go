package support

import (
	"fmt"
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type ResultErrorHandler struct{}

func NewResultErrorHandler() *ResultErrorHandler {
	return &ResultErrorHandler{}
}

func (h *ResultErrorHandler) HandleError(res http.ResponseWriter, req *http.Request, err error) {

	switch err := err.(type) {
	case interfaces.HttpError:
		res.WriteHeader(err.StatusCode())
		res.Write([]byte(err.ErrorMessage()))
	default:
		fmt.Printf("Error: %e", err)
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("Internal Server Error"))
	}

}
