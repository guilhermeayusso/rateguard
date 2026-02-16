package ratelimit

import "time"

// CounterStore abstracts the storage used to count requests.
// Implementations should be safe for concurrent use.
type CounterStore interface {
	// Allow increments the counter for the given key and returns whether it is still within the limit.
	// ttl defines how long the counter should live.
	Allow(key string, limit int, ttl time.Duration) (bool, error)
}
