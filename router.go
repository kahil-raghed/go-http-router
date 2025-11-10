package httprouter

import (
	"fmt"
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type ParamsBag map[string]string

type RouterConfig struct {
	interfaces.RouteHandlerFactory
}

type Router struct {
	groupPath        string
	groupMiddlewares [][]interfaces.RequestMiddleware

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
	handler := r.Config.RouteHandlerFactory.CreateRouteHandler(action)
	r.mux.Handle(fmt.Sprintf("%s %s", method, path), handler)
	r.resetState()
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
	handler := r.Config.RouteHandlerFactory.CreateRouteHandler(action)
	r.mux.Handle(path, handler)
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

func (b *Router) Group(path string, groupFn func(interfaces.Router)) {
	path = preparePath(path)
	rootMux := b.mux
	b.mux = http.NewServeMux()
	groupFn(b)

	rootMux.Handle(path+"/", http.StripPrefix(path, b.mux))
	b.mux = rootMux
}

// func handleWithMiddlewares(middlewares []interfaces.RequestMiddleware, handler http.Handler) http.Handler {
// 	for i := len(middlewares) - 1; i >= 0; i-- {
// 		handler = middlewares[i](handler)
// 	}
// 	return handler
// }

func (b *Router) resetState() {
	b.tempMiddlewares = nil
	b.tempPath = ""
}

func (b *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mux.ServeHTTP(w, r)
}
