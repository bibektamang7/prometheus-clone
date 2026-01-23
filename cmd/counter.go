package main

type Counter struct {
	Name   string
	Help   string
	Value  float64
	Labels map[string]string
}

var counters = make([]*Counter, 0)

func NewCounter(name, help string, lables map[string]string) *Counter {
	c := &Counter{
		Name: name,
		Help: help,
		Labels: lables,
	}

	counters = append(counters, c)
	return c
}


func (c *Counter) Inc() {
	c.Value++
}
