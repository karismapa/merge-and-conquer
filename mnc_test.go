package mnc

import (
	"reflect"
	"testing"
	"time"
)

func TestMnc_Handle_Success(t *testing.T) {
	tests := []struct {
		name     string
		inputs   []interface{}
		handler  func([]interface{}) []interface{}
		expected []interface{}
	}{
		{
			name:   "string processing",
			inputs: []interface{}{"hello", "world"},
			handler: func(inputs []interface{}) []interface{} {
				results := make([]interface{}, len(inputs))
				for i, input := range inputs {
					if s, ok := input.(string); ok {
						results[i] = s + "!"
					}
				}
				return results
			},
			expected: []interface{}{"hello!", "world!"},
		},
		{
			name:   "integer doubling",
			inputs: []interface{}{1, 2, 3},
			handler: func(inputs []interface{}) []interface{} {
				results := make([]interface{}, len(inputs))
				for i, input := range inputs {
					if num, ok := input.(int); ok {
						results[i] = num * 2
					}
				}
				return results
			},
			expected: []interface{}{2, 4, 6},
		},
		{
			name:   "mixed types",
			inputs: []interface{}{"test", 42, true},
			handler: func(inputs []interface{}) []interface{} {
				results := make([]interface{}, len(inputs))
				for i, input := range inputs {
					switch v := input.(type) {
					case string:
						results[i] = "processed_" + v
					case int:
						results[i] = v + 100
					case bool:
						results[i] = !v
					}
				}
				return results
			},
			expected: []interface{}{"processed_test", 142, false},
		},
		{
			name:   "empty arrays",
			inputs: []interface{}{},
			handler: func(inputs []interface{}) []interface{} {
				return []interface{}{}
			},
			expected: []interface{}{},
		},
		{
			name:   "single element",
			inputs: []interface{}{"single"},
			handler: func(inputs []interface{}) []interface{} {
				return []interface{}{"processed"}
			},
			expected: []interface{}{"processed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mnc{handler: tt.handler}

			// Create output channels
			outputs := make([]chan interface{}, len(tt.inputs))
			for i := range outputs {
				outputs[i] = make(chan interface{}, 1)
			}

			// Call handle
			m.handle(tt.inputs, outputs)

			// Collect results
			results := make([]interface{}, len(outputs))
			for i, output := range outputs {
				select {
				case result := <-output:
					results[i] = result
				case <-time.After(100 * time.Millisecond):
					t.Fatalf("Timeout waiting for result %d", i)
				}

				// Verify channel is closed
				select {
				case _, ok := <-output:
					if ok {
						t.Errorf("Channel %d should be closed but is still open", i)
					}
				default:
					// Channel should be closed and drained
				}
			}

			// Compare results
			if !reflect.DeepEqual(results, tt.expected) {
				t.Errorf("handle() results = %v, want %v", results, tt.expected)
			}
		})
	}
}

// Benchmark test
func BenchmarkMnc_Handle(b *testing.B) {
	m := &mnc{
		handler: func(inputs []interface{}) []interface{} {
			results := make([]interface{}, len(inputs))
			for i, input := range inputs {
				if num, ok := input.(int); ok {
					results[i] = num * 2
				}
			}
			return results
		},
	}

	inputs := []interface{}{1, 2, 3, 4, 5}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		outputs := make([]chan interface{}, len(inputs))
		for j := range outputs {
			outputs[j] = make(chan interface{}, 1)
		}

		m.handle(inputs, outputs)

		// Drain channels to prevent memory leaks
		for _, output := range outputs {
			select {
			case <-output:
			default:
			}
		}
	}
}
