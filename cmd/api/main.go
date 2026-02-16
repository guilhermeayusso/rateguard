package main

import (
	"context"
	"log"

	"github.com/go-redis/redis/v8"

	"github.com/guilhermeayusso/rateguard/internal/config"
	"github.com/guilhermeayusso/rateguard/internal/httpapi"
	"github.com/guilhermeayusso/rateguard/internal/ratelimit"
)

func main() {
	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr()})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("could not connect to redis at %s: %v", cfg.Redis.Addr(), err)
	}

	store := ratelimit.NewRedisStore(rdb)
	guard := ratelimit.New(store, cfg.RateLimit)

	srv := httpapi.NewServer(cfg, guard)
	log.Printf("http: listening on %s", cfg.HTTP.Addr())
	log.Fatal(srv.ListenAndServe())
}
