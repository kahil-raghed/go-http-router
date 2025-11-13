package support

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type ResponseWriter struct {
	interfaces.HttpMessageEncoder
}

func NewResponseWriter(httpMessageEncoder interfaces.HttpMessageEncoder) *ResponseWriter {
	return &ResponseWriter{httpMessageEncoder}
}

func (r *ResponseWriter) WriteResponse(res http.ResponseWriter, req *http.Request, response interfaces.HttpResponse) {

	status := response.StatusCode()
	body := response.Body()
	var bytes []byte = nil

	if body != nil {
		encodeResult, err := r.EncodeMessageAndSetContentType(res, req, response.Body)
		bytes = encodeResult
		if err != nil {
			panic("Failed to write response")
		}
	}

	res.WriteHeader(status)
	res.Write(bytes)
}
