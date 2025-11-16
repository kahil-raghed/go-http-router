package support

import (
	"net/http"
	"reflect"

	"github.com/go-playground/validator/v10"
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
	var bodyPtr any = nil
	for i := 0; i < numIn; i++ {
		fieldType := typeOfTarget.In(i)
		switch fieldType {
		case reflect.TypeOf((*http.ResponseWriter)(nil)).Elem():
			arguments[i] = reflect.ValueOf(res)
		case reflect.TypeOf(req):
			arguments[i] = reflect.ValueOf(req)
		default:
			bodyPtr, err = fd._resolveBody(req, fieldType)
			arguments[i] = reflect.ValueOf(bodyPtr)
			if fieldType.Kind() != reflect.Pointer {
				arguments[i] = arguments[i].Elem()
			}
			if err != nil {
				return nil, err
			}
		}
	}

	if bodyPtr != nil && reflect.TypeOf(bodyPtr).Elem().Kind() == reflect.Struct {
		err := validator.New().Struct(bodyPtr)

		switch err := err.(type) {
		case *validator.InvalidValidationError:
		case validator.ValidationErrors:
			return nil, err
		case nil:
		}

	}

	return reflect.ValueOf(target).Call(arguments), nil

}

func (fd *FunctionDispatcher) _resolveBody(req *http.Request, fieldType reflect.Type) (any, error) {

	isPointerField := fieldType.Kind() == reflect.Pointer
	if isPointerField {
		fieldType = fieldType.Elem()
	}
	bodyPtr := reflect.New(fieldType).Interface()
	err := fd.HttpMessageReader.ReadAndUnmarshalRequest(req, bodyPtr)
	if err != nil {
		return nil, err
	}
	return bodyPtr, nil
}
