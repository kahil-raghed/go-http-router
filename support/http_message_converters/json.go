package httpmessageconverters

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type JsonHttpMessageConverter struct{}

func NewJsonHttpMessageConverter() *JsonHttpMessageConverter {
	return &JsonHttpMessageConverter{}
}

func (j *JsonHttpMessageConverter) ReadAndUnmarshalRequest(req *http.Request, target interface{}) error {
	bytes, err := io.ReadAll(req.Body)
	if err != nil {
		return ErrReadFailed
	}

	err = json.Unmarshal(bytes, target)
	if err != nil {
		return ErrUnmarshalFailed
	}

	return nil
}

func (j *JsonHttpMessageConverter) SupportsRequest(req *http.Request) bool {
	return req.Header.Get("Content-Type") == "application/json"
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
