package httprouter

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
	"gitlab.com/kahilraghed/go-http-router/support"
	httpmessageconverters "gitlab.com/kahilraghed/go-http-router/support/http_message_converters"
)

type RouterBuilder struct {
	httpMessageReader       interfaces.HttpMessageReader
	httpMessageWriter       interfaces.HttpMessageEncoder
	functionDispatcher      interfaces.FunctionDispatcher
	resultHandler           interfaces.ResultHandler
	panicHandler            interfaces.PanicHandler
	resultErrorHandler      interfaces.ResultErrorHandler
	responseWriter          interfaces.ResponseWriter
	routeHandlerFactory     interfaces.RouteHandlerFactory
	middlewareRunnerFactory interfaces.MiddlewareRunnerFactory
}

func BuildRouter() *RouterBuilder {
	return &RouterBuilder{}
}

func (b *RouterBuilder) _GetHttpMessageReader() interfaces.HttpMessageReader {
	if b.httpMessageReader == nil {
		jsonConverter := httpmessageconverters.NewJsonHttpMessageConverter()

		formUrlEncodedConverter := httpmessageconverters.NewFormUrlEncodedHttpMessageConverter()

		readers := []interfaces.HttpMessageReader{
			jsonConverter,
			formUrlEncodedConverter,
		}

		b.httpMessageReader = httpmessageconverters.NewDelegateHttpMessageConverter(
			readers,
			jsonConverter,
		)
	}
	return b.httpMessageReader
}

func (b *RouterBuilder) HttpMessageReader(httpMessageReader interfaces.HttpMessageReader) *RouterBuilder {
	b.httpMessageReader = httpMessageReader
	return b
}

func (b *RouterBuilder) _GetHttpMessageWriter() interfaces.HttpMessageEncoder {
	jsonConverter := httpmessageconverters.NewJsonHttpMessageConverter()

	return jsonConverter
}

func (b *RouterBuilder) HttpMessageWriter(httpMessageWriter interfaces.HttpMessageEncoder) *RouterBuilder {
	b.httpMessageWriter = httpMessageWriter
	return b
}

func (b *RouterBuilder) _GetFunctionDispatcher() interfaces.FunctionDispatcher {
	if b.functionDispatcher == nil {
		b.functionDispatcher = support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
			HttpMessageReader: b._GetHttpMessageReader(),
		})
	}
	return b.functionDispatcher
}

func (b *RouterBuilder) FunctionDispatcher(functionDispatcher interfaces.FunctionDispatcher) *RouterBuilder {
	b.functionDispatcher = functionDispatcher
	return b
}

func (b *RouterBuilder) _GetResultHandler() interfaces.ResultHandler {
	if b.resultHandler == nil {
		b.resultHandler = support.NewResultHandler(&support.ResultHandlerConfig{})
	}
	return b.resultHandler
}

func (b *RouterBuilder) ResultHandler(resultHandler interfaces.ResultHandler) *RouterBuilder {
	b.resultHandler = resultHandler
	return b
}

func (b *RouterBuilder) _GetPanicHandler() interfaces.PanicHandler {
	if b.panicHandler == nil {
		b.panicHandler = support.NewPlaceholderPanicHandler()
	}
	return b.panicHandler
}

func (b *RouterBuilder) PanicHandler(panicHandler interfaces.PanicHandler) *RouterBuilder {
	b.panicHandler = panicHandler
	return b
}

func (b *RouterBuilder) _GetMiddlewareRunnerFactory() interfaces.MiddlewareRunnerFactory {
	if b.middlewareRunnerFactory == nil {
		b.middlewareRunnerFactory = support.NewMiddlewareRunnerFactory()
	}
	return b.middlewareRunnerFactory
}

func (b *RouterBuilder) MiddlewareRunnerFactory(middlewareRunnerFactory interfaces.MiddlewareRunnerFactory) *RouterBuilder {
	b.middlewareRunnerFactory = middlewareRunnerFactory
	return b
}

func (b *RouterBuilder) _GetResultErrorHandler() interfaces.ResultErrorHandler {
	if b.resultErrorHandler == nil {
		b.resultErrorHandler = support.NewResultErrorHandler()
	}
	return b.resultErrorHandler
}

func (b *RouterBuilder) ResultErrorHandler(resultErrorHandler interfaces.ResultErrorHandler) *RouterBuilder {
	b.resultErrorHandler = resultErrorHandler
	return b
}

func (b *RouterBuilder) _GetResponseWriter() interfaces.ResponseWriter {
	if b.responseWriter == nil {
		b.responseWriter = support.NewResponseWriter(
			b._GetHttpMessageWriter(),
		)
	}
	return b.responseWriter
}

func (b *RouterBuilder) ResponseWriter(responseWriter interfaces.ResponseWriter) *RouterBuilder {
	b.responseWriter = responseWriter
	return b
}

func (b *RouterBuilder) _GetRouteHandlerFactory() interfaces.RouteHandlerFactory {
	if b.routeHandlerFactory == nil {
		b.routeHandlerFactory = support.NewRouteHandlerFactory(&support.RouteHandlerConfig{
			FunctionDispatcher: b._GetFunctionDispatcher(),
			ResultHandler:      b._GetResultHandler(),
			HttpMessageEncoder: b._GetHttpMessageWriter(),
			ResultErrorHandler: b._GetResultErrorHandler(),
			ResponseWriter:     b._GetResponseWriter(),
		})
	}
	return b.routeHandlerFactory
}

func (b *RouterBuilder) RouteHandlerFactory(routeHandlerFactory interfaces.RouteHandlerFactory) *RouterBuilder {
	b.routeHandlerFactory = routeHandlerFactory
	return b
}

func (b *RouterBuilder) Build() *Router {

	return &Router{
		mux: http.NewServeMux(),
		Config: &RouterConfig{
			RouteHandlerFactory:     b._GetRouteHandlerFactory(),
			MiddlewareRunnerFactory: b._GetMiddlewareRunnerFactory(),
			PanicHandler:            b._GetPanicHandler(),
		},
	}
}
