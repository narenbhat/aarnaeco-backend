package pubsub

import (
	"sync"
)

type LocationBroker struct {
	mu        sync.RWMutex
	listeners map[string]map[chan string]bool
}

func NewLocationBroker() *LocationBroker {
	return &LocationBroker{
		listeners: make(map[string]map[chan string]bool),
	}
}

func (b *LocationBroker) Subscribe(pickupID string) chan string {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan string, 10)
	if _, exists := b.listeners[pickupID]; !exists {
		b.listeners[pickupID] = make(map[chan string]bool)
	}
	b.listeners[pickupID][ch] = true
	return ch
}

func (b *LocationBroker) Unsubscribe(pickupID string, ch chan string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if channels, exists := b.listeners[pickupID]; exists {
		delete(channels, ch)
		close(ch)
		if len(channels) == 0 {
			delete(b.listeners, pickupID)
		}
	}
}

func (b *LocationBroker) Publish(pickupID string, data string) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if channels, exists := b.listeners[pickupID]; exists {
		for ch := range channels {
			select {
			case ch <- data:
			default:
				// Avoid blocking the broker if client channel is slow/full
			}
		}
	}
}
