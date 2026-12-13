package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	mu       sync.RWMutex
	sends    sync.WaitGroup
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	started  bool
	stopped  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}
	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup
	var once sync.Once
	var firstErr error

	for _, handler := range c.handlers {
		workers.Add(1)
		go func(fn func(context.Context) error) {
			defer workers.Done()

			if err := fn(ctx); err != nil {
				once.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(handler)
	}

	<-ctx.Done()
	c.mu.Lock()
	c.stopped = true
	close(c.done)
	c.mu.Unlock()

	workers.Wait()
	c.sends.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	return firstErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	ch, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return errChanNotFound
	}
	if c.stopped {
		c.mu.Unlock()

		return errStopped
	}
	c.sends.Add(1)
	c.mu.Unlock()
	defer c.sends.Done()

	select {
	case <-c.done:
		return errStopped
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", errChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}

	return data, nil
}
