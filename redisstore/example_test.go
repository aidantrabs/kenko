package redisstore_test

import (
	"context"

	"github.com/aidantrabs/kenko"
	"github.com/aidantrabs/kenko/redisstore"
)

func ExampleNew() {
	store := redisstore.New("localhost:6379",
		redisstore.WithPassword("secret"),
		redisstore.WithKeyPrefix("myapp:health"),
	)
	defer func() { _ = store.Client().Close() }()

	k, err := kenko.New(
		kenko.WithTarget("api", "https://api.example.com/health"),
		kenko.WithStore(store),
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// check results are written to the "myapp:health" hash in Redis
	go k.Run(ctx)
}
