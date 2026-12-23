package custom

import (
	"context"
	"time"
)

type Context struct {
	pai     context.Context
	valores map[string]any
}

func NewContext(pai context.Context, valores map[string]any) context.Context {
	return &Context{
		pai:     pai,
		valores: valores,
	}
}

func (c *Context) Deadline() (time.Time, bool) {
	return time.Time{}, false
}

func (c *Context) Done() <-chan struct{} {
	return nil
}

func (c *Context) Err() error {
	return nil
}

func (c *Context) Value(key any) any {
	if v, ok := c.valores[key.(string)]; ok {
		return v
	}

	return c.pai.Value(key)
}
