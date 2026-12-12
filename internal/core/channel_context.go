package core

import (
	"context"
	"errors"
)

// ChannelMessage is an outgoing message sent through a channel.
type ChannelMessage struct {
	ReqID   uint32
	Route   string
	Payload []byte
	Options []RequestOption
}

type ChannelConnectionContext struct {
    ConnectionID uint32
    Request      *Request
}

type ChannelConnectionHandlerFunc func (*ChannelConnectionContext)

// ChannelHandlerFunc handles a message received through an established channel.
type ChannelHandlerFunc func(*ChannelContext)

// ChannelSender sends a channel message to a connection.
type ChannelSender interface {
	SendToChannel(connectionID uint32, message ChannelMessage) error
}

// ChannelContext provides access to an established channel.
type ChannelContext struct {
	Request      *Request
	ConnectionID uint32

	sender   ChannelSender
	active   bool
	writeErr error
}

func NewChannelContext(request *Request, connectionID uint32, sender ChannelSender) *ChannelContext {
	return &ChannelContext{
		Request:      request,
		ConnectionID: connectionID,
		sender:       sender,
		active:       true,
	}
}

// Context returns the standard request context.
func (c *ChannelContext) Context() context.Context {
	if c == nil || c.Request == nil {
		return context.Background()
	}
	return c.Request.Context()
}

// Send sends a payload to the current channel.
func (c *ChannelContext) SendBytes(payload []byte) {
	c.SendMessage(ChannelMessage{Payload: payload})
}

// SendMessage sends a message with optional metadata to the current channel.
func (c *ChannelContext) SendMessage(message ChannelMessage) {
	if c == nil || !c.active {
		return
	}
	if c.sender == nil {
		return
	}

	_ = c.sender.SendToChannel(c.ConnectionID, message)
}

// Broadcast sends a message to all connected channels.
func (c *ChannelContext) Broadcast(message ChannelMessage) {
	_ = c.sendToChannel(0, message)
}

func (c *ChannelContext) sendToChannel(connectionID uint32, message ChannelMessage) error {
	if c == nil || !c.active {
		return ErrChannelContextExpired
	}
	if c.sender == nil {
		return ErrChannelUnavailable
	}

	err := c.sender.SendToChannel(connectionID, message)
	if err != nil && c.writeErr == nil {
		c.writeErr = err
	}

	return err
}

// Err returns the first error produced while writing to this channel.
func (c *ChannelContext) Err() error {
	if c == nil {
		return ErrChannelContextExpired
	}
	return c.writeErr
}

// Expire invalidates the context after its callback has returned.
func (c *ChannelContext) Expire() {
	if c == nil {
		return
	}
	c.active = false
	c.sender = nil
	c.Request = nil
}

var (
	ErrChannelContextExpired = errors.New("mrc: channel context expired")
	ErrChannelUnavailable    = errors.New("mrc: channel sender unavailable")
)
