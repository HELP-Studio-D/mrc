### Update

- Updated the integration test client to use MMA protocol version `2`.
- Added response route parsing to support the updated MMA v0.4.0 response format.
- Updated response body length calculation to include route, options, and payload.
- Fixed response section parsing to respect the configured `RouteOrder`, `OptionsOrder`, and `PayloadOrder`.
- Fixed response stream desynchronization when processing multiple requests over a single TCP connection.

- Add new functions for work with LogConfig(mma part) via `WithLoggingConfig`, `WithLoggingConfigEnabled`, `WithLoggingConfigQueue`, `WithLoggingConfigANSI`, `WithLoggingConfigShowTarget`, `WithLoggingConfigLevel`

LogConfig: 
```go
type LoggingConfig struct {
    QueueCapacity uint16
    Enabled bool
    Level LogLevel
    ShowTarget bool
    Ansi bool
    Lossy bool
}
```
*From Go API