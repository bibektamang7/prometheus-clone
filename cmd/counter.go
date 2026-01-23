package cmd

type CounterOpts struct {
	Name   string
	Help   string
	Value  float64
	Labels map[string]string
}

type Counter struct {
	CounterOpts
}

func NewCounter(opts CounterOpts) *Counter {
	c := &Counter{
		CounterOpts: opts,
	}

	return c
}

func (c *Counter) Inc() {}
