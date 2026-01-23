package main

import (
	"fmt"
	"net/http"
	"time"
)

func handleMetrices(w http.ResponseWriter, r *http.Request) {
	for _, c := range counters {
		fmt.Fprintf(w, "# HELP %s %s\n", c.Name, c.Help)
		fmt.Fprintf(w, "# TYPE %s counter\n", c.Name)

		if len(c.Labels) == 0 {
			fmt.Fprintf(w, "%s %f\n", c.Name, c.Value)
			continue
		}
	}
}

func main() {
	counter := NewCounter(
		"checkouts_total",
		"Total number of checkouts",
		map[string]string{"payment": "stripe"},
	)

	go func() {
		for {
			time.Sleep(5 * time.Second)
			counter.Inc()
		}
	}()

	http.HandleFunc("/metrics", handleMetrices)
	http.ListenAndServe(":8000", nil)

}
