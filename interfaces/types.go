package interfaces

import (
	"net/http"
	"reflect"
)

type HttpError interface {
	error
	StatusCode() int
	ErrorMessage() string
}

type ParamsBag map[string]string

type FunctionDispatcher interface {
	Dispatch(res http.ResponseWriter, req *http.Request, target any) ([]reflect.Value, error)
}

type FunctionDispatcherFactory interface {
	CreateFunctionDispatcher() FunctionDispatcher
}

type RouteHandler http.Handler

type RouteHandlerFactory interface {
	CreateRouteHandler(action any) http.Handler
}

// resolve an argument for function based on its type
type ArgumentResolver interface {
	Resolve(res http.ResponseWriter, req *http.Request, t reflect.Type) reflect.Value
	CanResolve(t reflect.Type) bool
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

type HttpMessageReader interface {
	ReadAndUnmarshalRequest(req *http.Request, target any) error
	SupportsRequest(req *http.Request) bool
}

type HttpMessageEncoder interface {
	EncodeMessageAndSetContentType(res http.ResponseWriter, req *http.Request, target any) ([]byte, error)
}

type HttpMessageReaderWriter interface {
	HttpMessageReader
	HttpMessageEncoder
}

type NextFunc func()

type RequestMiddleware interface {
	ServeHTTP(res http.ResponseWriter, req *http.Request, next NextFunc)
}

type Router interface {
	Get(path string, handler any)

	Post(path string, handler any)

	Put(path string, handler any)

	Patch(path string, handler any)

	Delete(path string, handler any)

	Options(path string, handler any)

	Head(path string, handler any)

	Any(path string, handler any)

	Method(method string, path string, handler any)

	AnyOf(methods []string, path string, handler any)

	Group(string, func(Router))

	Middleware(RequestMiddleware) Router

	Middlewares([]RequestMiddleware) Router

	Prefix(path string) Router

	ServeHTTP(http.ResponseWriter, *http.Request)
}
