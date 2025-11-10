package httpmessageconverters

// type DelegateHttpMessageConverter struct {
// 	Parsers []interfaces.HttpMessageReader
// 	Writer  interfaces.HttpMessageEncoder
// }

// func NewDelegateHttpMessageConverter() *DelegateHttpMessageConverter {
// 	jsonConverter := NewJsonHttpMessageConverter()
// 	return &DelegateHttpMessageConverter{
// 		Parsers: []interfaces.HttpMessageReader{
// 			jsonConverter,
// 		},
// 		Writer: jsonConverter,
// 	}
// }

// func (j *DelegateHttpMessageConverter) ReadAndUnmarshalRequest(req http.Request, target interface{}) error {

// 	converterer := j.findConverterer(&req)
// 	if converterer == nil {
// 		return ErrUnsupportedRequestContentType
// 	}

// 	bytes, err := io.ReadAll(req.Body)
// 	defer req.Body.Close()
// 	if err != nil {
// 		return ErrReadFailed
// 	}

// 	err = json.Unmarshal(bytes, target)
// 	if err != nil {
// 		return ErrUnmarshalFailed
// 	}

// 	return nil
// }

// func (delegateHttpMessageConverter *DelegateHttpMessageConverter) findConverterer(req *http.Request) interfaces.HttpMessageReader {
// 	for _, converter := range delegateHttpMessageConverter.Parsers {
// 		if converter.SupportsRequest(req) {
// 			return converter
// 		}
// 	}
// 	return nil
// }

// func (delegateHttpMessageConverter *DelegateHttpMessageConverter) SupportsRequest(req *http.Request) bool {
// 	for _, converter := range delegateHttpMessageConverter.Parsers {
// 		if converter.SupportsRequest(req) {
// 			return true
// 		}
// 	}
// 	return false
// }

// func (delegateHttpMessageConverter *DelegateHttpMessageConverter) MarshalAndWriteResponse(writer http.ResponseWriter, target interface{}) error {
// 	return delegateHttpMessageConverter.Writer.EncodeMessage(writer, target)
// }
