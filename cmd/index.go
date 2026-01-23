package main

import (
	"net/http"
	"time"
)


func handleMetrices(w http.ResponseWriter, r *http.Request) {
	
}

func main() {
	counterOpts := CounterOpts{
		Name: "checkouts_total"	,
		Value: 0,
		Help: "Total number of checkouts",
		Labels: map[string]string{"payment": "stripe"},
	}
	counter := NewCounter(counterOpts)	

	go func() {
		for {
			time.Sleep(5 * time.Second)
			counter.Inc()	
		}
	}()

	http.HandleFunc("/metrics", handleMetrices)
	http.ListenAndServe(":8000", nil)
}
