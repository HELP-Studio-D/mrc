
package tests

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"

	mrc "github.com/HELP-Studio-D/mrc"
)

func TestIntegration_OnceMultipleRequests(t *testing.T) {
	cfg, err := mrc.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}

	port := freeTCPPort(t)

	cfg.Server.BindIP = "127.0.0.1"
	cfg.Server.Port = port
	cfg.SystemNotifications = false

	engine, err := mrc.New(cfg)
	if err != nil {
		t.Fatalf("create Engine: %v", err)
	}

	engine.Handle("ECHO", func(c *mrc.Context) {
		caseID, exists := c.Request.GetOption("case")

		if !exists {
			c.AbortWithStatus(mrc.StatusBadRequest)
			return
		}

		c.AddResponseOption("x-case", caseID)

		c.Bytes(
			mrc.StatusOK,
			"application/octet-stream",
			c.Request.Payload,
		)
	})

	runCtx, cancel := context.WithCancel(context.Background())

	runDone := make(chan struct{})
	var runErr error

	go func() {
		runErr = engine.Run(runCtx)
		close(runDone)
	}()

	// Run owns the server lifecycle.
	// Cleanup cancels Run and waits for its completion.
	t.Cleanup(func() {
		cancel()

		select {
		case <-runDone:
			if runErr != nil {
				t.Errorf("Engine.Run: %v", runErr)
			}

		case <-time.After(5 * time.Second):
			engine.Close()
			t.Error("Engine did not stop within 5 seconds")
		}

		engine.Close()
	})

	// Wait until the native server has started.
	var boundPort int

	startupDeadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(startupDeadline) {
		boundPort, err = engine.BoundPort()
		if err == nil {
			break
		}

		select {
		case <-runDone:
			t.Fatalf("Engine.Run exited before startup: %v", runErr)
		default:
		}

		time.Sleep(10 * time.Millisecond)
	}

	if err != nil {
		t.Fatalf("server did not start: %v", err)
	}

	address := net.JoinHostPort(
		cfg.Server.BindIP,
		strconv.Itoa(boundPort),
	)

	client, err := dialMMATestClient(address, cfg.Server.Framer)
	if err != nil {
		t.Fatalf("connect MMA client: %v", err)
	}
	defer client.Close()

	testCases := []struct {
		name    string
		reqID   uint32
		payload []byte
	}{
		{
			name:    "text",
			reqID:   1,
			payload: []byte("hello"),
		},
		{
			name:    "library",
			reqID:   2,
			payload: []byte("MRC 0.4"),
		},
		{
			name:    "binary",
			reqID:   3,
			payload: []byte{0x00, 0xFF, 0x01, 0x80, 0x42},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := client.RoundTrip(
				"ECHO",
				tc.reqID,
				tc.payload,
				[]wireOption{
					{
						key:   "case",
						value: tc.name,
					},
				},
			)

			if err != nil {
				t.Fatalf("RoundTrip: %v", err)
			}

			if got.opcode != uint8(mrc.StatusOK) {
				t.Errorf(
					"unexpected opcode: got %d, want %d",
					got.opcode,
					mrc.StatusOK,
				)
			}

			if got.version != mmaVersion {
				t.Errorf(
					"unexpected protocol version: got %d, want %d",
					got.version,
					mmaVersion,
				)
			}

			if got.reqID != tc.reqID {
				t.Errorf(
					"unexpected ReqID: got %d, want %d",
					got.reqID,
					tc.reqID,
				)
			}

			if !bytes.Equal(got.payload, tc.payload) {
				t.Errorf(
					"unexpected payload: got %v, want %v",
					got.payload,
					tc.payload,
				)
			}

			options := make(map[string]string, len(got.options))

			for _, option := range got.options {
				options[option.key] = option.value
			}

			if len(options) != 2 {
				t.Errorf(
					"unexpected number of response options: got %d, want 2",
					len(options),
				)
			}

			if value := options["x-case"]; value != tc.name {
				t.Errorf(
					"unexpected x-case: got %q, want %q",
					value,
					tc.name,
				)
			}

			if value := options["content-type"]; value != "application/octet-stream" {
				t.Errorf(
					"unexpected content-type: got %q",
					value,
				)
			}
		})
	}
}

func freeTCPPort(t *testing.T) uint16 {
	t.Helper()

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("allocate TCP port: %v", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port

	if err := listener.Close(); err != nil {
		t.Fatalf("release temporary TCP listener: %v", err)
	}

	if port <= 0 || port > 65535 {
		t.Fatalf("invalid allocated port: %d", port)
	}

	return uint16(port)
}

var _ = fmt.Sprintf
