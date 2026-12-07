package mrc

import "github.com/HELP-Studio-D/mrc/low"

func (e *Engine) sendToChannel(connectionID uint32, message ChannelMessage) {
	if e == nil || e.server == nil {
		panic(ErrServerNotInitialized)
	}

	e.server.SendToChannel(connectionID, low.Response{
		Opcode:  low.StatusMessage,
		ReqID:   message.ReqID,
		Payload: message.Payload,
		Options: message.Options,
	})
}

func (e *Engine) broadcast(message ChannelMessage) {
	e.sendToChannel(0, message)
}
