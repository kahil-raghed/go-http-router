package support

import (
	"net/http"
	"reflect"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type FunctionDispatcherConfig struct {
	interfaces.HttpMessageReader
}

type FunctionDispatcher struct {
	*FunctionDispatcherConfig
}

func NewFunctionDispatcher(config *FunctionDispatcherConfig) *FunctionDispatcher {
	return &FunctionDispatcher{
		FunctionDispatcherConfig: config,
	}
}

func (fd *FunctionDispatcher) Dispatch(res http.ResponseWriter, req *http.Request, target any) ([]reflect.Value, error) {

	typeOfTarget := reflect.TypeOf(target)
	numIn := typeOfTarget.NumIn()
	var err error
	arguments := make([]reflect.Value, numIn)
	for i := 0; i < numIn; i++ {
		fieldType := typeOfTarget.In(i)
		switch fieldType {
		case reflect.TypeOf(res):
			arguments[i] = reflect.ValueOf(res)
		case reflect.TypeOf(req):
			arguments[i] = reflect.ValueOf(req)
		default:
			if fieldType.Kind() == reflect.Pointer {
				arguments[i] = reflect.New(fieldType.Elem())
				err = fd.HttpMessageReader.ReadAndUnmarshalRequest(req, arguments[i].Interface())
			} else {
				arguments[i] = reflect.New(fieldType)
				err = fd.HttpMessageReader.ReadAndUnmarshalRequest(req, arguments[i].Interface())
				arguments[i] = arguments[i].Elem()
			}
			if err != nil {
				return nil, err
			}
		}
	}
	return reflect.ValueOf(target).Call(arguments), nil

}
