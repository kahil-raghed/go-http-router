package interfaces

type SseEvent interface {
	Event() string
	Data() string
}

type SseObserver interface {
	Notify(event SseEvent)
	Channel() <-chan SseEvent
}

type SseObserverFactory interface {
	CreateObserver() SseObserver
}

type SseEventSource interface {
	NotifyAll(event SseEvent)
	Subscribe(observer SseObserver)
	Unsubscribe(observer SseObserver)
}
