package httpmessageconverters

type HttpConverterError string

func (err HttpConverterError) Error() string {
	return string(err)
}

const (
	ErrReadFailed                    = HttpConverterError("failed to read request body")
	ErrUnmarshalFailed               = HttpConverterError("failed to unmarshal request body")
	ErrUnsupportedRequestContentType = HttpConverterError("unsupported request content type")
	ErrInvalidRequest                = HttpConverterError("invalid request")
	// responses

	ErrResponseMarshalFailed = HttpConverterError("failed to marshal response")
	ErrResponseWriteFailed   = HttpConverterError("failed to write response")
)
