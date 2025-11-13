package support

import (
	"net/http"
	"reflect"
)

type ResultHandlerConfig struct {
}

type ResultHandler struct {
	ResultHandlerConfig *ResultHandlerConfig
}

func NewResultHandler(config *ResultHandlerConfig) *ResultHandler {
	return &ResultHandler{
		ResultHandlerConfig: config,
	}
}

func (r *ResultHandler) HandleResults(res http.ResponseWriter, req *http.Request, results []reflect.Value) (any, error) {
	var responseBody any
	var err error

	switch len(results) {
	case 0:
		return nil, nil
	case 1:
		result := results[0]
		if result.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
			err, _ = result.Interface().(error)
		} else {
			responseBody = result.Interface()
		}
	case 2:
		responseBody = results[0].Interface()
		err, _ = results[1].Interface().(error)
	}

	return responseBody, err
}
