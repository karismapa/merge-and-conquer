package mnc

import (
	"time"
)

type mnc struct {
	batchSize    int
	waitDuration time.Duration
	handler      Handler
	io           chan io
}

type io struct {
	input  interface{}
	output chan interface{}
}

type Handler func(inputs []interface{}) (outputs []interface{})

// Do wrap your input into an io struct:
// 1. it generate output channel,
// 2. wrap your input and output channel in io struct, and
// 3. pass io to be handled by handler
func (m *mnc) Do(input interface{}) (res interface{}) {
	chOut := make(chan interface{})

	io := io{
		input:  input,
		output: chOut,
	}

	m.io <- io
	res = <-chOut

	return
}

// Run a background process that receive input from io channel and pass received io to handler
func (m *mnc) run() {
	var inputs []interface{}
	var outputs []chan interface{}
	var ticker *time.Ticker = &time.Ticker{}
	var do bool

	for {
		// waiting for input
		select {

		// got io input
		case io := <-m.io:
			inputs = append(inputs, io.input)
			outputs = append(outputs, io.output)

			if len(inputs) == 1 {
				// wait for a certain duration (waitDuration) for the inputs to be filled.
				// if waitDuration passed and inputs is not filled, ticker will be used to
				// trigger handler execution
				ticker = time.NewTicker(m.waitDuration)
			}

		// got ticker
		case <-ticker.C:
			do = true
		}

		// check if trigger condition is met:
		// 1. inputs length is equal to batchSize, or
		// 2. wait until ticker ticks
		if len(inputs) == m.batchSize || do {
			go m.handle(inputs, outputs)
			inputs = []interface{}{}
			outputs = []chan interface{}{}

			do = false

		}
	}
}

func (m *mnc) handle(inputs []interface{}, outputs []chan interface{}) {
	if len(inputs) != len(outputs) {
		for _, output := range outputs {
			close(output)
		}
		return
	}

	// execute handler
	res := m.handler(inputs)

	if len(res) != len(outputs) {
		for _, output := range outputs {
			close(output)
		}
		return
	}

	for i, r := range res {
		outputs[i] <- r
		close(outputs[i])
	}
}
