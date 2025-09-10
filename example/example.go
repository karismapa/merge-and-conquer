package main

import (
	"context"
	"log"
	"math/rand"
	"sync"
	"time"

	mnc "github.com/karismapa/merge-and-conquer"
)

// uncomment each block to see how mnc perform with different setting

// BatchSize: define how many data should be put together before executing main task, while
// TaskSize: define how many data we want to process

var (
	// case 1:
	// task size is the multiplicaton of batch size.
	// because batch size always fulfilled, mnc will always imediately execute the main task

	BatchSize = 5
	TaskSize  = 10

	// // case 2:
	// // task size is not the multiplication of batch size.
	// // mnc will wait for the batch size to be full. but because batch size will never full,
	// // it will just wait until ticker tick before executing main task

	// BatchSize = 5
	// TaskSize  = 7
)

func main() {
	mncClient, err := mnc.Init(collectiveHandler,
		mnc.WithBatchSize(BatchSize),
		mnc.WithWaitDuration(100*time.Millisecond), // wait for 100ms for the batch size to be filled
	)
	if err != nil {
		log.Fatalf("fail to initiate mnc, err: %v", err)
	}

	var wg sync.WaitGroup
	var startTime time.Time = time.Now()

	for taskNumber := range TaskSize {
		wg.Add(1)
		go func(tn int) {
			defer wg.Done()
			productIdx := rand.Intn(len(DummyProductNames))
			productName := DummyProductNames[productIdx]
			productNumber := mncClient.Do(productName)
			log.Printf("task: %d; product index: %d; product name: %s; product number: %d\n", tn, productIdx, productName, productNumber)
		}(taskNumber)
	}

	wg.Wait()

	log.Printf("all tasks finished. elapsed time %v", time.Since(startTime))
}

var DummyProductNames = []string{
	"LunaGlow Desk Lamp",         // 180
	"Zenith Gaming Mouse",        // 190
	"Solaris Backpack 25L",       // 200
	"EchoFlow Water Bottle",      // 210
	"Nimbus Smartwatch Pro",      // 210
	"PixelNest Photo Frame",      // 210
	"TerraBrew Coffee Maker",     // 220
	"SwiftCharge Power Bank",     // 220
	"Aurora Wireless Earbuds",    // 230
	"BreezeComfort Office Chair", // 260
}

// collectiveHandler is responsible for
func collectiveHandler(inputs []interface{}) (outputs []interface{}) {
	ctx := context.Background()
	reqPayloads := make([]string, len(inputs))

	for idx, input := range inputs {
		productName, ok := input.(string)
		if ok {
			reqPayloads[idx] = productName
		}
	}

	respPayloads, _ := dummyHTTPCall_bulkOptimizedProcess(ctx, reqPayloads)

	outputs = make([]interface{}, len(respPayloads))
	for idx, respPayload := range respPayloads {
		outputs[idx] = respPayload
	}

	return
}

const PRODUCT_NUMBER_FACTOR = 10

var calledTimes int

// dummyHTTPCall_bulkOptimizedProcess is an endpoint that is optimized for bulk input
func dummyHTTPCall_bulkOptimizedProcess(_ context.Context, productNames []string) (productNumbers []int, err error) {
	calledTimes++
	log.Printf("dummy endpoint call %d with payload: %s", calledTimes, productNames)

	for _, productName := range productNames {
		productNumbers = append(productNumbers, len(productName)*PRODUCT_NUMBER_FACTOR)
	}
	return
}
