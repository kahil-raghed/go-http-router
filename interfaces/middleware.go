package interfaces

import "net/http"

type NextFunc func(res http.ResponseWriter, req *http.Request)

type RequestMiddleware interface {
	ServeHTTP(res http.ResponseWriter, req *http.Request, next NextFunc)
}

type MiddlewareRunner interface {
	ServeHTTP(res http.ResponseWriter, req *http.Request)
}

type MiddlewareRunnerFactory interface {
	NewMiddlewareRunner(middlewares []RequestMiddleware, handler http.Handler) MiddlewareRunner
}
