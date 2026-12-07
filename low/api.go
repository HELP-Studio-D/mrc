package low

import cabi "github.com/Edestuss0/MMA/go"

// API exposes low-level operations to code using an mrc.Engine.
// Lifecycle methods are intentionally excluded: the High engine owns them.
type API interface {
	ChangeConfig(cfg cabi.ServerConfig) error
	BoundPort() (int, error)
	Handle(route string, handler Handler) error
	HandleChannel(route string, handler ChannelHandler) error
	HandleChannelAsync(route string, handler ChannelHandler) error
	OnChannelConnect(handler ChannelHandler) error
	OnChannelDisconnect(handler ChannelHandler) error
	OnChannelConnectAsync(handler ChannelHandler) error
	OnChannelDisconnectAsync(handler ChannelHandler) error
	SendToChannel(connectionID uint32, message Response) error
}
