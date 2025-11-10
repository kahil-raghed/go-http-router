package httprouter

import (
	"net/http"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
	"gitlab.com/kahilraghed/go-http-router/support"
	httpmessageconverters "gitlab.com/kahilraghed/go-http-router/support/http_message_converters"
)

type RouterBuilder struct {
	httpMessageReader   interfaces.HttpMessageReader
	httpMessageWriter   interfaces.HttpMessageEncoder
	functionDispatcher  interfaces.FunctionDispatcher
	resultHandler       interfaces.ResultHandler
	panicHandler        interfaces.PanicHandler
	resultErrorHandler  interfaces.ResultErrorHandler
	routeHandlerFactory interfaces.RouteHandlerFactory
}

func BuildRouter() *RouterBuilder {
	return &RouterBuilder{}
}

func (b *RouterBuilder) GetHttpMessageReader() interfaces.HttpMessageReader {
	if b.httpMessageReader == nil {
		b.httpMessageReader = httpmessageconverters.NewJsonHttpMessageConverter()
	}
	return b.httpMessageReader
}

func (b *RouterBuilder) HttpMessageReader(httpMessageReader interfaces.HttpMessageReader) *RouterBuilder {
	b.httpMessageReader = httpMessageReader
	return b
}

func (b *RouterBuilder) GetHttpMessageWriter() interfaces.HttpMessageEncoder {
	if b.httpMessageWriter == nil {
		b.httpMessageWriter = httpmessageconverters.NewJsonHttpMessageConverter()
	}
	return b.httpMessageWriter
}

func (b *RouterBuilder) HttpMessageWriter(httpMessageWriter interfaces.HttpMessageEncoder) *RouterBuilder {
	b.httpMessageWriter = httpMessageWriter
	return b
}

func (b *RouterBuilder) GetFunctionDispatcher() interfaces.FunctionDispatcher {
	if b.functionDispatcher == nil {
		b.functionDispatcher = support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
			HttpMessageReader: b.GetHttpMessageReader(),
		})
	}
	return b.functionDispatcher
}

func (b *RouterBuilder) FunctionDispatcher(functionDispatcher interfaces.FunctionDispatcher) *RouterBuilder {
	b.functionDispatcher = functionDispatcher
	return b
}

func (b *RouterBuilder) GetResultHandler() interfaces.ResultHandler {
	if b.resultHandler == nil {
		b.resultHandler = support.NewResultHandler(&support.ResultHandlerConfig{
			HttpMessageEncoder: b.GetHttpMessageWriter(),
			ResultErrorHandler: b.GetResultErrorHandler(),
		})
	}
	return b.resultHandler
}

func (b *RouterBuilder) ResultHandler(resultHandler interfaces.ResultHandler) *RouterBuilder {
	b.resultHandler = resultHandler
	return b
}

func (b *RouterBuilder) GetPanicHandler() interfaces.PanicHandler {
	if b.panicHandler == nil {
		b.panicHandler = support.NewPlaceholderPanicHandler()
	}
	return b.panicHandler
}

func (b *RouterBuilder) PanicHandler(panicHandler interfaces.PanicHandler) *RouterBuilder {
	b.panicHandler = panicHandler
	return b
}

func (b *RouterBuilder) GetResultErrorHandler() interfaces.ResultErrorHandler {
	if b.resultErrorHandler == nil {
		b.resultErrorHandler = support.NewResultErrorHandler()
	}
	return b.resultErrorHandler
}

func (b *RouterBuilder) ResultErrorHandler(resultErrorHandler interfaces.ResultErrorHandler) *RouterBuilder {
	b.resultErrorHandler = resultErrorHandler
	return b
}

func (b *RouterBuilder) GetRouteHandlerFactory() interfaces.RouteHandlerFactory {
	if b.routeHandlerFactory == nil {
		b.routeHandlerFactory = support.NewRouteHandlerFactory(&support.RouteHandlerConfig{
			FunctionDispatcher: b.GetFunctionDispatcher(),
			ResultHandler:      b.GetResultHandler(),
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
			RouteHandlerFactory: b.GetRouteHandlerFactory(),
		},
	}
}
