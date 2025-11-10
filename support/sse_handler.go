package support

import (
	"fmt"
	"net/http"
	"time"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

type SseHandler struct {
	eventSource     interfaces.SseEventSource
	observerFactory interfaces.SseObserverFactory
}

func NewSseHandler() *SseHandler {
	return &SseHandler{}
}

func (h *SseHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {

	flusher, ok := res.(http.Flusher)
	if !ok {
		http.Error(res, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/event-stream")
	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")
	res.WriteHeader(http.StatusOK)

	flusher.Flush()

	ob := h.observerFactory.CreateObserver()

	h.eventSource.Subscribe(ob)
	defer h.eventSource.Unsubscribe(ob)
	pingTicker := time.NewTicker(15 * time.Second)
	defer pingTicker.Stop()
	for {
		select {
		case <-req.Context().Done():
			return
		case event := <-ob.Channel():
			output := fmt.Sprintf("event: %s\ndata: %s\n\n", event.Event(), event.Data())
			res.Write([]byte(output))
			flusher.Flush()
		case <-pingTicker.C:
			res.Write([]byte(": ping\n\n"))
		}
	}

}
