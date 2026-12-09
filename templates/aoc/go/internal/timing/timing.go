package timing

import (
	"fmt"
	"time"
)

// Timing wraps each stage in a callback so every generated day reports its own
// wall time without repeating start/elapsed boilerplate per stage.
func Timing(label string, fn func()) {
	start := time.Now()
	fn()
	fmt.Printf("%s: %s\n", label, time.Since(start))
}
