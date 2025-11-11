package support

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type _MiddlewareQueue struct {
	next interfaces.NextFunc
}

type MiddlewareRunner struct {
	middlewares []interfaces.RequestMiddleware
	handler     http.Handler
}

func NewMiddlewareRunner(middlewares []interfaces.RequestMiddleware, handler http.Handler) *MiddlewareRunner {
	return &MiddlewareRunner{
		middlewares: middlewares,
		handler:     handler,
	}
}

func (r *MiddlewareRunner) ServeHTTP(res http.ResponseWriter, req *http.Request) {

	if len(r.middlewares) == 0 {
		r.handler.ServeHTTP(res, req)
		return
	}

	queue := make([]_MiddlewareQueue, len(r.middlewares))

	queue[len(r.middlewares)-1].next = func(res http.ResponseWriter, req *http.Request) {
		r.handler.ServeHTTP(res, req)
	}

	for i := 0; i < len(r.middlewares)-1; i++ {
		nextIndex := i + 1
		queue[i].next = func(res http.ResponseWriter, req *http.Request) {
			r.middlewares[nextIndex].ServeHTTP(res, req, queue[nextIndex].next)
		}
	}

	r.middlewares[0].ServeHTTP(res, req, queue[0].next)
}

type MiddlewareRunnerFactory struct{}

func NewMiddlewareRunnerFactory() interfaces.MiddlewareRunnerFactory {
	return &MiddlewareRunnerFactory{}
}

func (f *MiddlewareRunnerFactory) NewMiddlewareRunner(
	middlewares []interfaces.RequestMiddleware,
	handler http.Handler,
) interfaces.MiddlewareRunner {
	return NewMiddlewareRunner(middlewares, handler)
}
