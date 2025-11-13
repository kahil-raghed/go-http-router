package interfaces

import (
	"net/http"
	"reflect"
)

type RouteHandler http.Handler

type RouteHandlerFactory interface {
	CreateRouteHandler(action any) http.Handler
}

type ResultHandler interface {
	HandleResults(res http.ResponseWriter, req *http.Request, results []reflect.Value) (any, error)
}

type ResultErrorHandler interface {
	HandleError(res http.ResponseWriter, req *http.Request, err error) HttpResponse
}

type PanicHandler interface {
	HandlePanic(res http.ResponseWriter, req *http.Request, recover any)
}

type ResponseWriter interface {
	WriteResponse(res http.ResponseWriter, req *http.Request, response HttpResponse)
}
