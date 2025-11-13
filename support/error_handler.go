package support

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/httptypes"
	"gitlab.com/kahilraghed/go-http-router/interfaces"
	httpmessageconverters "gitlab.com/kahilraghed/go-http-router/support/http_message_converters"
)

type ResultErrorHandler struct{}

func NewResultErrorHandler() *ResultErrorHandler {
	return &ResultErrorHandler{}
}

func (h *ResultErrorHandler) HandleError(res http.ResponseWriter, req *http.Request, err error) interfaces.HttpResponse {
	var httpResponse interfaces.HttpResponse
	switch err := err.(type) {
	case httpmessageconverters.HttpConverterError:
		httpResponse = h.handleHttpConverterErrors(err)
	default:
		httpResponse = httptypes.NewHttpResponse(
			http.StatusInternalServerError,
			err.Error(),
			"",
		)
	}
	return httpResponse
}

func (h *ResultErrorHandler) handleHttpConverterErrors(err httpmessageconverters.HttpConverterError) interfaces.HttpResponse {
	switch err {
	case httpmessageconverters.ErrUnsupportedRequestContentType:
		return httptypes.NewHttpResponse(
			http.StatusUnsupportedMediaType,
			"Unsupported media type",
			"",
		)
	case httpmessageconverters.ErrReadFailed:
		return httptypes.NewHttpResponse(
			http.StatusBadRequest,
			"Bad request",
			"",
		)
	case httpmessageconverters.ErrInvalidRequest:
		return httptypes.NewHttpResponse(
			http.StatusBadRequest,
			"Bad request",
			"",
		)
	case httpmessageconverters.ErrUnmarshalFailed:
		return httptypes.NewHttpResponse(
			http.StatusBadRequest,
			"Bad request",
			"",
		)

	}

	return httptypes.NewHttpResponse(
		http.StatusBadRequest,
		"Bad request",
		"",
	)
}
