package scrape

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bibektamang7/prometheus-clone/internals/tsdb"
)

func scrape(url string) ([]tsdb.TimeSeries, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	ts := []tsdb.TimeSeries{}

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}

		parts := strings.Split(line, " ")
		if len(parts) != 2 {
			continue
		}

		value, _ := strconv.ParseFloat(parts[1], 64)
		ts = append(ts, tsdb.TimeSeries{
			Metric: parts[0],
			Value:  value,
			Time:   time.Now(),
		})

	}
	return ts, nil
}

var head = make([]tsdb.TimeSeries, 0)
var headLimit = 5

func fluskToDisk() {
	file, _ := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()

	for _, s := range head {
		line := fmt.Sprintf(
			"%s %f %d\n",
			s.Metric,
			s.Value,
			s.Time.Unix(),
		)

		file.WriteString(line)
	}
}

func appendTimeSeries(s tsdb.TimeSeries) {
	head = append(head, s)

	if len(head) >= headLimit {
		fluskToDisk()
		head = []tsdb.TimeSeries{}
	}
}

func startScraping() {
	ticker := time.NewTicker(15 * time.Second)

	for range ticker.C {
		ts, err := scrape("http://localhost:8080/metrics")
		if err != nil {
			fmt.Println("scrape error: ", err)
			continue
		}

		for _, s := range ts {
			appendTimeSeries(s)
		}

	}
}
