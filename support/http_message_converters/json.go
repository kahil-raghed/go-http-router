package httpmessageconverters

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"

	"gitlab.com/kahilraghed/go-http-router/httptypes"
)

type JsonHttpMessageConverter struct{}

func NewJsonHttpMessageConverter() *JsonHttpMessageConverter {
	return &JsonHttpMessageConverter{}
}

func (j *JsonHttpMessageConverter) ReadAndUnmarshalRequest(req *http.Request, target interface{}) error {
	if !j.SupportsRequest(req) {
		return ErrUnsupportedRequestContentType
	}
	bytes, err := io.ReadAll(req.Body)
	if err != nil {
		return ErrReadFailed
	}

	err = json.Unmarshal(bytes, target)
	switch err.(type) {
	case *json.UnmarshalTypeError:
		return &SchemaError{
			Target: target,
		}
	case *json.SyntaxError:
		return ErrInvalidRequest
	case *json.InvalidUnmarshalError:
		panic(fmt.Errorf("can't unmarshal type %s", reflect.TypeOf(target).String()))
	}

	return nil
}

func (j *JsonHttpMessageConverter) SupportsRequest(req *http.Request) bool {
	contentType := req.Header.Get("Content-Type")
	return httptypes.ParseContentType(contentType).Format == "json"

}

func (jsonHttpMessageConverter *JsonHttpMessageConverter) EncodeMessageAndSetContentType(res http.ResponseWriter, req *http.Request, target interface{}) ([]byte, error) {
	bytes, err := json.Marshal(target)
	if err != nil {
		panic(fmt.Errorf("can't encode controller return type %t", target))
	}

	res.Header().Set("Content-Type", jsonHttpMessageConverter.GetResponseContentType())

	return bytes, nil
}

func (j *JsonHttpMessageConverter) GetResponseContentType() string {
	return "application/json"
}
