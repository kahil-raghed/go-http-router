package test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	httprouter "gitlab.com/kahilraghed/go-http-router"
	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type AttachHeaderMiddleware struct {
	Text string
}

func (m *AttachHeaderMiddleware) ServeHTTP(res http.ResponseWriter, req *http.Request, next interfaces.NextFunc) {
	res.Header().Set("X-Test", m.Text)
	next(res, req)
}

func TestRouter(t *testing.T) {
	r := httprouter.BuildRouter().Build()

	r.
		Middlewares([]interfaces.RequestMiddleware{&AttachHeaderMiddleware{"Test"}, &AttachHeaderMiddleware{"Test2"}}).
		Get("/hello", func() string {
			return "Hello"
		})
	r.
		Prefix("/parent").
		Group(func(r interfaces.Router) {
			r.Get("/child", func() string {
				return "child"
			})
		})
	server := httptest.NewServer(r)

	resp, err := server.Client().Get(server.URL + "/parent/child")
	if err != nil {
		t.Fatal(err)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}

	if resp.Header.Get("X-Test") != "Test2" {
		t.Log("missing X-Test header")
	}

	if !bytes.Equal(bodyBytes, []byte("Hello")) {
		t.Logf("expected \"%s\", Got: \"%s\"", "\"Hello\"", bodyBytes)
		t.Fail()
	}

}
