package conveyer

import (
	"context"
	"errors"
)

const undefinedData = "undefined"

var errChannelNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChan, outputChan := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans, outputChan := c.namedChannels(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan, outputChans := c.channel(input), c.namedChannels(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errChannelNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, ok := c.channels[output]
	if !ok {
		return "", errChannelNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) namedChannels(names []string) []chan string {
	channels := make([]chan string, 0, len(names))
	for _, name := range names {
		channels = append(channels, c.channel(name))
	}

	return channels
}
