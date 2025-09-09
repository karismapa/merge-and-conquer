package mnc

import (
	"errors"
	"time"
)

// Init initiate mnc
func Init(h Handler, opts ...Options) (m mnc, err error) {
	if h == nil {
		err = errors.New("nil handler")
		return
	}

	m = mnc{
		batchSize:    1,
		waitDuration: time.Second,
		handler:      h,
		io:           make(chan io),
	}

	for _, apply := range opts {
		apply(&m)
	}

	go m.run()

	return
}

type Options func(m *mnc)

// WithBatch define batch size. if not defined, batch size will use default value of 1
func WithBatchSize(batchSize int) (o Options) {
	return func(m *mnc) {
		if batchSize > 0 {
			m.batchSize = batchSize
		}
	}
}

// WithWaitDuration define wait time before batch size is fulfilled.
// if not defined, wait time will use default value of 1 second
func WithWaitDuration(waitDuration time.Duration) (o Options) {
	return func(m *mnc) {
		if waitDuration > 0 {
			m.waitDuration = waitDuration
		}
	}
}
