package httprouter

import (
	"fmt"
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type ParamsBag map[string]string

type RouterConfig struct {
	interfaces.RouteHandlerFactory
	interfaces.MiddlewareRunnerFactory
	interfaces.PanicHandler
}

type Router struct {
	tempPath        string
	tempMiddlewares []interfaces.RequestMiddleware

	Config *RouterConfig

	mux *http.ServeMux
}

func CreateDefaultRouter() *Router {
	return BuildRouter().Build()
}

func (r *Router) Get(path string, handler any) {
	r.Method(http.MethodGet, path, handler)
}

func (r *Router) Post(path string, handler any) {
	r.Method(http.MethodPost, path, handler)
}

func (r *Router) Put(path string, handler any) {
	r.Method(http.MethodPut, path, handler)
}

func (r *Router) Patch(path string, handler any) {
	r.Method(http.MethodPatch, path, handler)
}

func (r *Router) Delete(path string, handler any) {
	r.Method(http.MethodDelete, path, handler)
}

func (r *Router) Head(path string, handler any) {
	r.Method(http.MethodHead, path, handler)
}

func (r *Router) Options(path string, handler any) {
	r.Method(http.MethodOptions, path, handler)
}

func (r *Router) Method(method string, path string, action any) {
	path = preparePath(path)
	r._Handle(fmt.Sprintf("%s %s", method, path), action)
}

// var anyMethods = []string{
// 	http.MethodGet,
// 	http.MethodPost,
// 	http.MethodPut,
// 	http.MethodPatch,
// 	http.MethodDelete,
// }

func (r *Router) Any(path string, action any) {
	path = preparePath(path)
	r._Handle(path, action)
}

func (r *Router) _Handle(pattern string, action any) {
	handler := r.Config.RouteHandlerFactory.CreateRouteHandler(action)
	r._HandleHTTP(pattern, handler)
}

func (r *Router) _HandleHTTP(pattern string, handler http.Handler) {
	if len(r.tempMiddlewares) > 0 {
		handler = r.Config.MiddlewareRunnerFactory.NewMiddlewareRunner(r.tempMiddlewares, handler)
	}
	r.mux.Handle(pattern, handler)
	r.resetState()
}

func (r *Router) AnyOf(methods []string, path string, handler any) {
	for _, method := range methods {
		r.Method(method, path, handler)
	}
}

func (b *Router) Prefix(path string) interfaces.Router {
	b.tempPath = preparePath(path)
	return b
}

func (b *Router) Middleware(middleware interfaces.RequestMiddleware) interfaces.Router {
	if b.tempMiddlewares == nil {
		b.tempMiddlewares = []interfaces.RequestMiddleware{middleware}
	} else {
		b.tempMiddlewares = append(b.tempMiddlewares, middleware)
	}
	return b
}

func (b *Router) Middlewares(middlewares []interfaces.RequestMiddleware) interfaces.Router {
	b.tempMiddlewares = middlewares
	return b
}

func (r *Router) Group(groupFn func(interfaces.Router)) {

	// save state
	parentMux := r.mux
	path := preparePath(r.tempPath)
	middlewares := r.tempMiddlewares

	r.resetState()

	childMux := http.NewServeMux()
	r.mux = childMux

	groupFn(r)
	r.mux = parentMux
	r.tempMiddlewares = middlewares

	var handler http.Handler = childMux
	if path != "/" {
		handler = http.StripPrefix(path, childMux)
	} else {
		path = ""
	}

	r._HandleHTTP(path+"/", handler)
}

// func handleWithMiddlewares(middlewares []interfaces.RequestMiddleware, handler http.Handler) http.Handler {
// 	for i := len(middlewares) - 1; i >= 0; i-- {
// 		handler = middlewares[i](handler)
// 	}
// 	return handler
// }

func (r *Router) resetState() {
	r.tempMiddlewares = nil
	r.tempPath = ""
}

func (r *Router) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	handlePanic := func() {
		err := recover()
		if err != nil {
			r.Config.PanicHandler.HandlePanic(res, req, err)
		}
	}
	defer handlePanic()
	r.mux.ServeHTTP(res, req)
}
