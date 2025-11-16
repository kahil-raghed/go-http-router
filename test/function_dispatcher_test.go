package test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-playground/validator/v10"
	support "gitlab.com/kahilraghed/go-http-router/support"
)

// fakeReader is a test double for interfaces.HttpMessageReader.
// Adjust it if the real interface has more methods.
type fakeReader struct {
    t      *testing.T
    toFill any
    err    error
    called bool
}

func (fr *fakeReader) SupportsRequest(
    r *http.Request,
) bool {
    // For tests we can just say we support everything.
    return true
}

func (fr *fakeReader) ReadAndUnmarshalRequest(
    r *http.Request,
    v any,
) error {
    fr.called = true
    if fr.err != nil {
        return fr.err
    }

    if fr.toFill != nil {
        src := reflect.ValueOf(fr.toFill)
        dst := reflect.ValueOf(v)

        if src.Kind() != reflect.Pointer ||
            dst.Kind() != reflect.Pointer {
            fr.t.Fatalf(
                "fakeReader expects pointer types, got src %T, dst %T",
                fr.toFill,
                v,
            )
        }

        dst.Elem().Set(src.Elem())
    }
    return nil
}

func TestFunctionDispatcher_Dispatch_RequestAndPointerBody(t *testing.T) {
	type Body struct {
		Name string `json:"name"`
	}

	var gotReq *http.Request
	var gotBody *Body

	reader := &fakeReader{
		t:      t,
		toFill: &Body{Name: "foo"},
	}

	fd := support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
		HttpMessageReader: reader,
	})

	handler := func(r *http.Request, b *Body) string {
		gotReq = r
		gotBody = b
		return "ok"
	}

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	res := httptest.NewRecorder()

	out, err := fd.Dispatch(res, req, handler)
	if err != nil {
		t.Fatalf("Dispatch error: %v", err)
	}

	if !reader.called {
		t.Fatal("expected HttpMessageReader to be called")
	}

	if gotReq != req {
		t.Fatal("expected same *http.Request in handler")
	}

	if gotBody == nil || gotBody.Name != "foo" {
		t.Fatalf("unexpected body: %#v", gotBody)
	}

	if len(out) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(out))
	}
	if got := out[0].String(); got != "ok" {
		t.Fatalf("unexpected return value %q", got)
	}
}

func TestFunctionDispatcher_Dispatch_ValueBody(t *testing.T) {
	type Body struct {
		Name string `json:"name"`
	}

	reader := &fakeReader{
		t:      t,
		toFill: &Body{Name: "bar"},
	}

	fd := support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
		HttpMessageReader: reader,
	})

	var gotBody Body
	handler := func(b Body) {
		gotBody = b
	}

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	res := httptest.NewRecorder()

	out, err := fd.Dispatch(res, req, handler)
	if err != nil {
		t.Fatalf("Dispatch error: %v", err)
	}

	if !reader.called {
		t.Fatal("expected HttpMessageReader to be called")
	}

	if len(out) != 0 {
		t.Fatalf("expected no return values, got %d", len(out))
	}

	if gotBody.Name != "bar" {
		t.Fatalf("unexpected body: %#v", gotBody)
	}
}

func TestFunctionDispatcher_Dispatch_ValidationError(t *testing.T) {
	type Body struct {
		Name string `validate:"required"`
	}

	reader := &fakeReader{
		t:      t,
		toFill: &Body{}, // Name empty -> invalid
	}

	fd := support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
		HttpMessageReader: reader,
	})

	called := false
	handler := func(b *Body) {
		called = true
	}

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	res := httptest.NewRecorder()

	out, err := fd.Dispatch(res, req, handler)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if _, ok := err.(validator.ValidationErrors); !ok {
		t.Fatalf(
			"expected validator.ValidationErrors, got %T: %v",
			err,
			err,
		)
	}

	if out != nil {
		t.Fatalf("expected nil return slice, got %#v", out)
	}

	if called {
		t.Fatal("expected handler not to be called on validation error")
	}
}

func TestFunctionDispatcher_Dispatch_BodyReaderError(t *testing.T) {
	type Body struct {
		Name string
	}

	reader := &fakeReader{
		t:   t,
		err: errors.New("boom"),
	}

	fd := support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
		HttpMessageReader: reader,
	})

	called := false
	handler := func(b *Body) {
		called = true
	}

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	res := httptest.NewRecorder()

	out, err := fd.Dispatch(res, req, handler)
	if err == nil {
		t.Fatal("expected error from HttpMessageReader, got nil")
	}

	if out != nil {
		t.Fatalf("expected nil return slice, got %#v", out)
	}

	if called {
		t.Fatal("expected handler not to be called on reader error")
	}
}

func TestFunctionDispatcher_Dispatch_RequestParam(t *testing.T) {
	// Body type with no validation tags.
	type Body struct {
	}

	reader := &fakeReader{
		t:      t,
		toFill: &Body{},
	}

	fd := support.NewFunctionDispatcher(&support.FunctionDispatcherConfig{
		HttpMessageReader: reader,
	})

	var gotReq *http.Request
	handler := func(r *http.Request, _ Body) {
		gotReq = r
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	res := httptest.NewRecorder()

	_, err := fd.Dispatch(res, req, handler)
	if err != nil {
		t.Fatalf("Dispatch error: %v", err)
	}

	if gotReq != req {
		t.Fatal("expected same *http.Request in handler")
	}
}
