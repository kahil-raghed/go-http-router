package support

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/httptypes"
	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type RouteHandlerFactory struct {
	Config *RouteHandlerConfig
}

func NewRouteHandlerFactory(config *RouteHandlerConfig) *RouteHandlerFactory {
	return &RouteHandlerFactory{
		Config: config,
	}
}

func (f *RouteHandlerFactory) CreateRouteHandler(action any) http.Handler {
	return NewRouteHandler(f.Config, action)
}

type RouteHandlerConfig struct {
	FunctionDispatcher interfaces.FunctionDispatcher
	ResultHandler      interfaces.ResultHandler
	HttpMessageEncoder interfaces.HttpMessageEncoder
	ResultErrorHandler interfaces.ResultErrorHandler
	ResponseWriter     interfaces.ResponseWriter
}

type RouteHandler struct {
	config *RouteHandlerConfig
	action any
	// middlewares []interfaces.RequestMiddleware
}

func NewRouteHandler(
	config *RouteHandlerConfig,
	action any,
) *RouteHandler {
	return &RouteHandler{
		config: config,
		action: action,
	}
}

func (h *RouteHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	var httpResponse interfaces.HttpResponse

	results, err := h.config.FunctionDispatcher.Dispatch(res, req, h.action)
	if err != nil {
		h.handleErrors(res, req, err)
		return
	}

	returnValue, err := h.config.ResultHandler.HandleResults(res, req, results)

	if err != nil {
		h.handleErrors(res, req, err)
		return
	}

	httpResponse, isHttpResponse := returnValue.(interfaces.HttpResponse)

	if !isHttpResponse {
		httpResponse = httptypes.NewHttpResponse(http.StatusOK, returnValue, "")
	}

	h.config.ResponseWriter.WriteResponse(res, req, httpResponse)
}

func (h *RouteHandler) handleErrors(res http.ResponseWriter, req *http.Request, err error) {
	httpResponse := h.config.ResultErrorHandler.HandleError(res, req, err)
	h.config.ResponseWriter.WriteResponse(res, req, httpResponse)
}
