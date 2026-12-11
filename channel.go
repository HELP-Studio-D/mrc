package mrc

import "github.com/HELP-Studio-D/mrc/low"

func (e *Engine) sendToChannel(connectionID uint32, message ChannelMessage) error {
	if e == nil || e.server == nil {
		panic(ErrServerNotInitialized)
	}

	return e.server.SendToChannel(connectionID, low.Response{
		Opcode:  low.StatusMessage,
		ReqID:   message.ReqID,
		Route:   message.Route,
		Payload: message.Payload,
		Options: message.Options,
	})
}

func (e *Engine) broadcast(message ChannelMessage) error {
	return e.sendToChannel(0, message)
}
