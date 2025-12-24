package httpmessageconverters

import (
	"net/http"
	"strings"

	"github.com/go-playground/form/v4"
)

type FormUrlEncodedHttpMessageConverter struct {
}

func NewFormUrlEncodedHttpMessageConverter() *FormUrlEncodedHttpMessageConverter {
	return &FormUrlEncodedHttpMessageConverter{}
}

func (j *FormUrlEncodedHttpMessageConverter) ReadAndUnmarshalRequest(req *http.Request, target any) error {
	if !j.SupportsRequest(req) {
		return ErrUnsupportedRequestContentType
	}

	err := req.ParseForm()

	if err != nil {
		return ErrUnmarshalFailed
	}

	decoder := form.NewDecoder()

	err = decoder.Decode(target, req.PostForm)

	if err != nil {
		return &SchemaError{
			Target: target,
		}
	}

	return nil
}

func (f *FormUrlEncodedHttpMessageConverter) SupportsRequest(req *http.Request) bool {
	contentType := req.Header.Get("Content-Type")
	return strings.HasPrefix(contentType, "application/x-www-form-urlencoded")
}
