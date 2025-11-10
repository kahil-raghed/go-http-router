package support

import (
	"net/http"
	"reflect"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type ResultHandlerConfig struct {
	interfaces.HttpMessageEncoder
	interfaces.ResultErrorHandler
}

type ResultHandler struct {
	ResultHandlerConfig *ResultHandlerConfig
}

func NewResultHandler(config *ResultHandlerConfig) *ResultHandler {
	return &ResultHandler{
		ResultHandlerConfig: config,
	}
}

func (r *ResultHandler) HandleResults(res http.ResponseWriter, req *http.Request, results []reflect.Value) {
	var returnValue any
	var err error

	if len(results) > 0 {
		returnValue = results[0].Interface()
	}
	if len(results) > 1 {
		err, _ = results[1].Interface().(error)
	}

	if err != nil {
		r.ResultHandlerConfig.ResultErrorHandler.HandleError(res, req, err)
		return
	}

	data, err := r.ResultHandlerConfig.HttpMessageEncoder.EncodeMessageAndSetContentType(res, req, returnValue)

	if err != nil {
		panic("unexpected encoding error")
	}
	res.WriteHeader(http.StatusOK)
	res.Write(data)
}
