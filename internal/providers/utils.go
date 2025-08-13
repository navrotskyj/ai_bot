package providers

import (
	"sync"
	"time"
)

type ChunkedBuffer struct {
	buffer    []byte
	chunkSize int
	mutex     sync.Mutex
	onChunk   func([]byte)
}

func NewChunkedBuffer(chunkSize int, onChunk func([]byte)) *ChunkedBuffer {
	return &ChunkedBuffer{
		chunkSize: chunkSize,
		onChunk:   onChunk,
		buffer:    make([]byte, 0, chunkSize*2),
	}
}

func (b *ChunkedBuffer) Write(p []byte) (n int, err error) {
	b.mutex.Lock()

	n = len(p)
	b.buffer = append(b.buffer, p...)

	for len(b.buffer) >= b.chunkSize {
		b.onChunk(b.buffer[:b.chunkSize])

		copy(b.buffer, b.buffer[b.chunkSize:])
		b.buffer = b.buffer[:len(b.buffer)-b.chunkSize]
	}

	b.mutex.Unlock()

	return n, nil
}

func (b *ChunkedBuffer) Flush() error {
	b.mutex.Lock()

	if len(b.buffer) > 0 {
		b.onChunk(b.buffer)
		b.buffer = b.buffer[:0]
	}

	b.mutex.Unlock()

	return nil
}

func Schedule(what func(), delay time.Duration) chan struct{} {
	stop := make(chan struct{})

	go func() {
		select {
		case <-time.After(delay):
			what()
		case <-stop:
			return
		}
	}()

	return stop
}
