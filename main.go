package main

import (
	"fmt"
	"sync"
)

// DigestAuth holds the HTTP Digest authentication state, including the
// nonce count, guarded by a mutex so concurrent requests are safe.
type DigestAuth struct {
	mu sync.Mutex
	nc int
}

// IncrementNonce atomically increments and returns the next nonce count.
func (d *DigestAuth) IncrementNonce() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nc++
	return d.nc
}

func main() {
	fmt.Println("Hello, Bounty Hunter!")
}
