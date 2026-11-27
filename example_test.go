package kenko_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/aidantrabs/kenko"
)

func ExampleNew() {
	k, err := kenko.New(
		kenko.WithTarget("google", "https://google.com"),
		kenko.WithInterval(10*time.Second),
	)
	if err != nil {
		panic(err)
	}

	// Ready is false until Run completes its first check cycle
	fmt.Println(k.Checker().Ready())
	// Output: false
}

func ExampleKenko_RegisterHandlers() {
	k, err := kenko.New(
		kenko.WithTarget("example", "https://example.com"),
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// /ready returns 503 until Run completes its first check cycle
	go k.Run(ctx)

	mux := http.NewServeMux()
	k.RegisterHandlers(mux)
	// mux now serves /health, /ready, and /status
}

func ExampleNewChecker() {
	c, err := kenko.NewChecker(
		kenko.WithTarget("api", "https://api.example.com/health"),
		kenko.WithInterval(15*time.Second),
		kenko.WithTimeout(3*time.Second),
	)
	if err != nil {
		panic(err)
	}

	// Ready is false until Run completes its first check cycle
	fmt.Println(c.Ready())
	// Output: false
}

func ExampleNewMemoryStore() {
	store := kenko.NewMemoryStore()
	err := store.Set(context.Background(), "api", kenko.Result{
		Target: "api",
		Status: kenko.StatusHealthy,
	})
	if err != nil {
		panic(err)
	}

	results, err := store.GetAll(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(results["api"].Status)
	// Output: healthy
}

func ExampleHandleHealth() {
	checker, err := kenko.NewChecker(
		kenko.WithTarget("example", "https://example.com"),
	)
	if err != nil {
		panic(err)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/health", nil)
	kenko.HandleHealth(checker)(w, r)

	fmt.Println(w.Code)
	fmt.Print(w.Body.String())
	// Output:
	// 200
	// {"status":"healthy"}
}

func ExampleHandleReady() {
	checker, err := kenko.NewChecker(
		kenko.WithTarget("example", "https://example.com"),
	)
	if err != nil {
		panic(err)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/ready", nil)
	kenko.HandleReady(checker)(w, r)

	fmt.Println(w.Code)
	fmt.Print(w.Body.String())
	// Output:
	// 503
	// {"status":"not_ready"}
}

func ExampleHandleStatus() {
	checker, err := kenko.NewChecker(
		kenko.WithTarget("example", "https://example.com"),
	)
	if err != nil {
		panic(err)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/status", nil)
	kenko.HandleStatus(checker)(w, r)

	fmt.Println(w.Code)
	fmt.Print(w.Body.String())
	// Output:
	// 200
	// {"targets":[]}
}
