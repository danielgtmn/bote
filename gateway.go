package bote

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Config configures a Gateway. At least one channel is required.
type Config struct {
	// Channels the Gateway sends through, chosen by Message.Channel.
	Channels []Channel
	// Default is the name of the channel for messages without a Channel.
	// Default: the first of Channels.
	Default string
	// Hooks run around every message; see Hooks.
	Hooks Hooks
}

// Hooks let the app (Config.Hooks) and extensions (Gateway.AddHooks) react
// to messages. Unset hooks are skipped; hooks run in the order they were
// added.
type Hooks struct {
	// BeforeSend runs before a message is handed to its channel. It may
	// change the message (add a footer, a header, rewrite recipients in a
	// test system) or refuse it by returning an error, which Send returns
	// as is: wrap it with Permanent if trying again will not help (e.g. a
	// recipient on a block list).
	BeforeSend func(ctx context.Context, m *Message) error
	// AfterSend runs after the channel returned, with its error (nil on
	// success), e.g. to log or count deliveries.
	AfterSend func(ctx context.Context, m Message, err error)
}

// Gateway routes messages to channels by name. It is itself a Sender and a
// Validator. It is safe for concurrent use.
type Gateway struct {
	channels map[string]Channel
	order    []string
	def      string
	hooksMu  sync.Mutex
	hooks    []Hooks
}

// ErrUnknownChannel means a message names a channel the Gateway does not
// have. It is permanent.
var ErrUnknownChannel = errors.New("bote: unknown channel")

// New checks the configuration and returns a Gateway.
func New(cfg Config) (*Gateway, error) {
	if len(cfg.Channels) == 0 {
		return nil, errors.New("bote: Config.Channels is empty")
	}
	g := &Gateway{channels: map[string]Channel{}, hooks: []Hooks{cfg.Hooks}}
	for _, c := range cfg.Channels {
		if c == nil {
			return nil, errors.New("bote: nil channel")
		}
		name := c.Name()
		if name == "" {
			return nil, fmt.Errorf("bote: channel %T has no name", c)
		}
		if _, dup := g.channels[name]; dup {
			return nil, fmt.Errorf("bote: channel %q added twice", name)
		}
		g.channels[name] = c
		g.order = append(g.order, name)
	}
	g.def = cfg.Default
	if g.def == "" {
		g.def = g.order[0]
	}
	if _, ok := g.channels[g.def]; !ok {
		return nil, fmt.Errorf("bote: default channel %q is not among the channels", g.def)
	}
	return g, nil
}

// AddHooks registers more hooks; they run after the ones already
// registered.
func (g *Gateway) AddHooks(h Hooks) {
	g.hooksMu.Lock()
	defer g.hooksMu.Unlock()
	g.hooks = append(g.hooks, h)
}

func (g *Gateway) allHooks() []Hooks {
	g.hooksMu.Lock()
	defer g.hooksMu.Unlock()
	return slices.Clone(g.hooks)
}

// Channel returns the channel with the given name.
func (g *Gateway) Channel(name string) (Channel, bool) {
	c, ok := g.channels[name]
	return c, ok
}

// Channels returns the names of the channels in the order they were
// configured.
func (g *Gateway) Channels() []string { return slices.Clone(g.order) }

func (g *Gateway) route(m Message) (Channel, error) {
	name := m.Channel
	if name == "" {
		name = g.def
	}
	c, ok := g.channels[name]
	if !ok {
		return nil, Permanent(fmt.Errorf("%w %q", ErrUnknownChannel, name))
	}
	return c, nil
}

// Validate checks m as its channel would (see Validator), without sending
// it and without running hooks.
func (g *Gateway) Validate(m Message) error {
	c, err := g.route(m)
	if err != nil {
		return err
	}
	return ValidateFor(c, m)
}

// Send runs the BeforeSend hooks, checks the message, hands it to its
// channel and runs the AfterSend hooks.
func (g *Gateway) Send(ctx context.Context, m Message) error {
	m = clone(m)
	hooks := g.allHooks()
	for _, h := range hooks {
		if h.BeforeSend != nil {
			if err := h.BeforeSend(ctx, &m); err != nil {
				return err
			}
		}
	}
	c, err := g.route(m)
	if err == nil {
		err = ValidateFor(c, m)
	}
	if err == nil {
		err = c.Send(ctx, m)
	}
	for _, h := range hooks {
		if h.AfterSend != nil {
			h.AfterSend(ctx, m, err)
		}
	}
	return err
}

// clone copies the slices and maps of m, so hooks can change them without
// touching the caller's message.
func clone(m Message) Message {
	m.To = slices.Clone(m.To)
	m.Cc = slices.Clone(m.Cc)
	m.Bcc = slices.Clone(m.Bcc)
	m.Attachments = slices.Clone(m.Attachments)
	m.Headers = maps.Clone(m.Headers)
	m.Tags = maps.Clone(m.Tags)
	return m
}

// Clone returns a copy of m whose slices and maps can be changed without
// touching m. Attachment data is shared.
func (m Message) Clone() Message { return clone(m) }
