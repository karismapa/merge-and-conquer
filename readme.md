# merge-and-conquer  

*A collective strategy for smarter task execution.*  

---

## 📖 Overview  
**merge-and-conquer** (mnc) is a wordplay on the classic **divide-and-conquer** strategy.  
Instead of splitting tasks into smaller subtasks, **merge-and-conquer** focuses on *merging* the necessary data from multiple callers, executing the task collectively, and then returning the processed results back to the respective caller.

This approach works for concurrent processes that use same upstream in which optimized for bulk data processing.

---

## 🚀 Features  
- **Data Merging** – Collects necessary input data from multiple sources/callers.
- **Collective Execution** – Performs the required task once for all merged data.
- **Result Distribution** – Returns only the relevant portion of the results to each caller.

---

## 📦 How to Use  

Download the package with go get:
```bash
# go get
$ go get -u github.com/karismapa/merge-and-conquer
```

Initiate mnc client in your code, and use it directly:
```go
package main

// mncHandler is a function that fulfill type mnc.Handler.
// in order to use mnc, you will need to handle:
// 1. how you combine multiple inputs, and
// 2. how you split bulk response into multiple outputs
func mncHandler(inputs []interface{}) (outputs []interface{}) {
    // 1: combine multiple inputs
    req := make([]string, len(inputs))
	for idx, input := range inputs {
		inputStr, ok := input.(string)
		if ok {
			req[idx] = inputStr
		}
	}

    // do bulk process
	resps, err := resourceWithBulkOptimizedPerformance(ctx, req)
    if err != nil {
        // handle error
        return
    }

    // 2: split response into outputs
	outputs = make([]interface{}, len(resps))
	for idx, resp := range resps {
		outputs[idx] = resp
	}
    return
}

func main() {
    // initiate mnc client
	mncClient, err := mnc.Init(
		mncHandler, // use here
		mnc.WithBatchSize(BatchSize),
		mnc.WithWaitDuration(100*time.Millisecond), // wait for 100ms for the batch size to be filled
	)
    if err != nil {
        // handle error
        return
    }

    // input receive empty interface, so you can put anything in it,
    // as long as you handle it in mncHandler
    result, err := mncClient.Do("some-input")
    if err != nil {
        // handle error
        return
    }

    // do next process with result
    ...
}
```

For a ready to use example, you can go to [Example](https://github.com/karismapa/merge-and-conquer/tree/main/example).