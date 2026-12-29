// Package counter is the smallest thing that can be replayed.
package counter

type Counter struct{ n int }

func (c *Counter) Add(by int) { c.n += by }
func (c *Counter) Reset()     { c.n = 0 }
func (c *Counter) Value() int { return c.n }
