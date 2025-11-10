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
	HandleResults(res http.ResponseWriter, req *http.Request, results []reflect.Value)
}

type ResultErrorHandler interface {
	HandleError(res http.ResponseWriter, req *http.Request, err error)
}

type PanicHandler interface {
	HandlePanic(res http.ResponseWriter, req *http.Request, recover any)
}
