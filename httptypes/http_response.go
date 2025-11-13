package httptypes

type HttpResponse struct {
	_StatusCode int
	_Type       string
	_Body       any
}

func NewHttpResponse(statusCode int, body any, type_ string) *HttpResponse {
	return &HttpResponse{
		_StatusCode: statusCode,
		_Body:       body,
		_Type:       type_,
	}
}

func (r *HttpResponse) StatusCode() int {
	if r._StatusCode == 0 {
		return 200
	}
	return r._StatusCode
}

func (r *HttpResponse) Body() any {
	return r._Body
}

func (r *HttpResponse) Type() string {
	return r._Type
}
