package prommetrics_test

import (
	"fmt"

	"github.com/aidantrabs/kenko"
	"github.com/aidantrabs/kenko/prommetrics"
	"github.com/prometheus/client_golang/prometheus"
)

func ExampleNew() {
	registry := prometheus.NewRegistry()
	reporter := prommetrics.New(
		prommetrics.WithRegistry(registry),
		prommetrics.WithNamespace("myapp"),
	)

	// pass the reporter to kenko.WithMetrics to record every check
	reporter.ReportCheck("api", kenko.StatusHealthy, 0.042)

	families, err := registry.Gather()
	if err != nil {
		panic(err)
	}
	for _, f := range families {
		fmt.Println(f.GetName())
	}
	// Output:
	// myapp_kenko_check_duration_seconds
	// myapp_kenko_check_total
	// myapp_kenko_target_up
}
