package core

import (
	"errors"
	"fmt"

	"github.com/goccy/go-json"
)

const (
	OptionContentType = "content-type"

	MIMEApplicationJSON = "application/json"
	MIMETextPlain       = "text/plain; charset=utf-8"
)

func (c *Context) Status(status Status) {
	_ = c.statusWithError(status)
}

// Status sets the response status without writing the payload
func (c *Context) statusWithError(status Status) error {
	if err := c.ensureWritable(); err != nil {
		return c.recordWriteError(err)
	}

	c.response.SetStatus(status)
	c.status = status
	return nil
}

func (c *Context) JSON(status Status, value any) {
	_ = c.jsonWithError(status, value)
}

// JSON serializes the object and sets it in the payload.
// The returned byte slice remains owned by the native ResponseBuilder until
// the MMA callback completes, so it must not be returned to a pool here.
func (c *Context) jsonWithError(status Status, value any) error {
	if err := c.ensureWritable(); err != nil {
		return c.recordWriteError(err)
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return c.recordWriteError(fmt.Errorf("mrc: JSON encode: %w", err))
	}

	return c.write(status, MIMEApplicationJSON, payload)
}

func (c *Context) Bytes(status Status, contentType string, bytes []byte) {
	_ = c.bytesWithError(status, contentType, bytes)
}

// Data writes arbitrary bytes to the payload
func (c *Context) bytesWithError(status Status, contentType string, bytes []byte) error {
	return c.write(status, contentType, bytes)
}

func (c *Context) String(status Status, format string, values ...any) {
	_ = c.stringWithError(status, format, values...)
}

// String sends a text payload
func (c *Context) stringWithError(status Status, format string, values ...any) error {
	value := fmt.Sprintf(format, values...)

	return c.write(
		status,
		MIMETextPlain,
		[]byte(value),
	)
}

// Unified internal operation for writing a response
func (c *Context) write(status Status, contentType string, payload []byte) error {
	if err := c.ensureWritable(); err != nil {
		return c.recordWriteError(err)
	}

	if contentType != "" {
		c.AddResponseOption(
			OptionContentType,
			contentType,
		)
	}

	c.response.SetStatus(status)
	c.response.SetPayload(payload)

	c.status = status
	c.responseSize = len(payload)
	c.written = true

	return nil
}

func (c *Context) AddResponseOption(key, value string) {
	_ = c.addResponseOptionWithError(key, value)
}

// AddResponseOption adds response metadata
func (c *Context) addResponseOptionWithError(key, value string) error {
	if err := c.ensureWritable(); err != nil {
		return c.recordWriteError(err)
	}

	if key == "" || value == "" {
		return c.recordWriteError(
			errors.New("mrc: option key and value cannot be empty"),
		)
	}

	if previous, exists := c.responseOptions[key]; exists {
		if previous == value {
			return nil
		}

		return c.recordWriteError(
			fmt.Errorf("mrc: response option %q already exists", key),
		)
	}

	c.response.AddOption(key, value)
	c.responseOptions[key] = value
	return nil
}

// AbortWithStatusJSON generates a JSON response and aborts the chain
func (c *Context) AbortWithStatusJSON(status Status, value any) {
	c.JSON(status, value)
	c.Abort()
}

// AbortWithStatus sets the status and interrupts the chain
func (c *Context) AbortWithStatus(status Status) {
	c.Status(status)
	c.Abort()
}

func (c *Context) ensureWritable() error {
	if c == nil || !c.active {
		return ErrContextExpired
	}

	if c.response == nil {
		return ErrResponseUnavailable
	}

	if c.written {
		return ErrResponseAlreadySent
	}

	return nil
}

func (c *Context) recordWriteError(err error) error {
	if err != nil && c.writeErr == nil {
		c.writeErr = err
	}

	return err
}
