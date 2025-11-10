package support

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
	httpmessageconverters "gitlab.com/kahilraghed/go-http-router/support/http_message_converters"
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
	results, err := h.config.FunctionDispatcher.Dispatch(res, req, h.action)
	if err != nil {
		h.handleErrors(res, req, err)
		return
	}

	h.config.ResultHandler.HandleResults(res, req, results)
}

func (h *RouteHandler) handleErrors(res http.ResponseWriter, req *http.Request, err error) {
	switch err {
	case httpmessageconverters.ErrUnsupportedRequestContentType:
		res.WriteHeader(http.StatusUnsupportedMediaType)
		return
	case httpmessageconverters.ErrInvalidRequest:
		res.WriteHeader(http.StatusUnprocessableEntity)
	}
}

func (h *RouteHandler) runMiddleware(
	res http.ResponseWriter,
	req *http.Request,
	middleware interfaces.RequestMiddleware,
) {

}
