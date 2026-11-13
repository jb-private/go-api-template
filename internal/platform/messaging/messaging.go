package messaging

import "context"

type Event struct {
	Key     string
	Payload []byte
	Headers map[string]string
}
type Publisher interface {
	Publish(context.Context, string, Event) error
}
type Handler func(context.Context, Event) error
type Consumer interface {
	Subscribe(context.Context, string, Handler) error
}
