# Changelog

## [0.4.0] - 2026-12-07

### Added

- **New Low-level API:** introduced the `mrc/low` package, providing direct access to MMA server operations without the High-level abstractions.
- **Engine module access:** added `Engine.Low`, `Engine.Auth`, and `Engine.Middleware` as entry points to the corresponding modules.
- **Standalone Low-level server:** added `low.New()` and `low.NewWithTLS()` with independent `Start()` and `Close()` lifecycle management.
- **Extended Channel API:** added support for asynchronous Channel handlers and connection lifecycle callbacks (`OnChannelConnect`, `OnChannelDisconnect`).
- **System notifications:** added `WithSystemNotifications()` and `WithSystemOutput()` for configurable Engine lifecycle logging.
- **Server configuration:** added `WriteTimeout` and `SocketBackoff` settings, along with `WithWriteTimeout()` and `WithSocketBackoff()` options.
- **Shared internal core:** introduced `internal/core` to centralize Context, Request, ChannelContext, status codes, and handler contracts.

### Changed

- **MMA dependency:** upgraded from `v0.2.1` to `v0.3.0`.
- **Architecture:** reorganized MRC into separate packages for Low-level operations, authentication, middleware, and routing. The root package now acts as the High-level Engine facade.
- **Authentication:** moved authentication implementation into `mrc/auth` and Claims into `mrc/auth/claims`.
- **Routing:** moved route registration and group management into `mrc/router`. Route prefixes and names are joined using dot-separated segments.
- **Middleware:** moved middleware implementation to use shared internal handler contracts and added the `Engine.Middleware` API.
- **Engine lifecycle:** changed `Run()` to `Run(ctx context.Context)`. The High-level Engine now owns server startup and shuts down when the context is canceled or `Close()` is called.
- **Shutdown handling:** improved concurrent `Close()` handling. Successful closure is idempotent, and failed native shutdown attempts can be retried.
- **Context response API:** simplified response-writing methods by removing their error return values. Context-level write errors can be inspected through `Context.Err()`.
- **Channel API:** changed payload sending to `SendBytes()` and unified message-based sending through `ChannelMessage`.

### Breaking Changes

- `Engine.Run()` now requires a `context.Context` argument.
- Removed `Engine.Stop()`. Use `Engine.Run(ctx)` and `Engine.Close()` for the High-level lifecycle.
- Low-level lifecycle management is available through the standalone `mrc/low` package. `Engine.Low` deliberately does not expose `Start()` or `Close()`.
- `Context.Data()` was replaced by `Context.Bytes()`.
- Context response methods such as `JSON()`, `String()`, `Status()`, and `AbortWithStatus()` no longer return errors.
- `ChannelContext.Send()` was replaced by `ChannelContext.SendBytes()`. Channel sending methods no longer return errors.
- `Engine.SendToChannel()` and `Engine.Broadcast()` no longer return errors. Use the Low-level API when direct error handling is required.
- `RouterGroup.Handle()` no longer returns an error.