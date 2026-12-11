package tests

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
	"unicode/utf8"

	mrc "github.com/HELP-Studio-D/mrc"
)

const (
	mmaVersion         = 2
	mmaOpcodeOnce      = 2
	testIOTimeout      = 5 * time.Second
	reservedSuffixSize = 12
)

type wireOption struct {
	key   string
	value string
}

type wireResponse struct {
	opcode  uint8
	version uint8
	reqID   uint32
	route   string
	options []wireOption
	payload []byte
}

type mmaTestClient struct {
	conn   net.Conn
	framer mrc.FramerConfig
}

func dialMMATestClient(
	address string,
	framer mrc.FramerConfig,
) (*mmaTestClient, error) {
	if err := validateFramer(framer); err != nil {
		return nil, fmt.Errorf("validate framer: %w", err)
	}

	conn, err := net.DialTimeout("tcp", address, testIOTimeout)
	if err != nil {
		return nil, fmt.Errorf("dial MMA server: %w", err)
	}

	return &mmaTestClient{
		conn:   conn,
		framer: framer,
	}, nil
}

func (c *mmaTestClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}

	return c.conn.Close()
}

func (c *mmaTestClient) RoundTrip(
	route string,
	reqID uint32,
	payload []byte,
	options []wireOption,
) (*wireResponse, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("MMA client is not connected")
	}

	if err := c.conn.SetDeadline(time.Now().Add(testIOTimeout)); err != nil {
		return nil, err
	}
	defer c.conn.SetDeadline(time.Time{})

	frame, err := encodeOnceRequest(
		c.framer,
		route,
		reqID,
		payload,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}

	if err := writeAll(c.conn, frame); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}

	response, err := readOnceResponse(c.conn, c.framer)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return response, nil
}

func encodeOnceRequest(
	framer mrc.FramerConfig,
	route string,
	reqID uint32,
	payload []byte,
	options []wireOption,
) ([]byte, error) {
	if err := validateFramer(framer); err != nil {
		return nil, err
	}

	if route == "" || !utf8.ValidString(route) {
		return nil, fmt.Errorf("invalid route")
	}

	routeBytes := []byte(route)

	if len(routeBytes) > 255 {
		return nil, fmt.Errorf("route exceeds 255 bytes")
	}

	if len(options) > 255 {
		return nil, fmt.Errorf("too many options")
	}

	encodedOptions, err := encodeOptions(options, framer.OptionsKeyFirst)
	if err != nil {
		return nil, err
	}

	bodyLength := uint64(len(routeBytes)) +
		uint64(len(encodedOptions)) +
		uint64(len(payload))

	if bodyLength > uint64(framer.MaxMessageLength) {
		return nil, fmt.Errorf("request exceeds maximum message length")
	}

	if uint64(len(payload)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("payload exceeds uint32")
	}

	headerLength := int(framer.HeaderLength)
	header := make([]byte, headerLength)

	// Fixed header fields. Positions in FramerConfig are 1-based.
	header[int(framer.OpcodePos)-1] = mmaOpcodeOnce
	header[int(framer.VersionPos)-1] = mmaVersion
	header[int(framer.RouteLenPos)-1] = uint8(len(routeBytes))
	header[int(framer.OptionsCountPos)-1] = uint8(len(options))

	suffixStart := headerLength - reservedSuffixSize

	if err := putOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.OptionsLenOrder,
		uint32(len(encodedOptions)),
	); err != nil {
		return nil, err
	}

	if err := putOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.PayloadLenOrder,
		uint32(len(payload)),
	); err != nil {
		return nil, err
	}

	if err := putOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.ReqIDOrder,
		reqID,
	); err != nil {
		return nil, err
	}

	// Request body consists of route, options and payload.
	sections := [3][]byte{}

	sections[int(framer.RouteOrder)-1] = routeBytes
	sections[int(framer.OptionsOrder)-1] = encodedOptions
	sections[int(framer.PayloadOrder)-1] = payload

	frame := make([]byte, 0, headerLength+int(bodyLength))
	frame = append(frame, header...)

	for _, section := range sections {
		frame = append(frame, section...)
	}

	return frame, nil
}

func encodeOptions(
	options []wireOption,
	keyFirst bool,
) ([]byte, error) {
	var buffer bytes.Buffer

	for _, option := range options {
		key := []byte(option.key)
		value := []byte(option.value)

		if len(key) == 0 || len(value) == 0 {
			return nil, fmt.Errorf("option key and value cannot be empty")
		}

		if len(key) > 65535 || len(value) > 65535 {
			return nil, fmt.Errorf("option exceeds uint16 length")
		}

		var lengths [4]byte

		binary.BigEndian.PutUint16(lengths[0:2], uint16(len(key)))
		binary.BigEndian.PutUint16(lengths[2:4], uint16(len(value)))

		_, _ = buffer.Write(lengths[:])

		if keyFirst {
			_, _ = buffer.Write(key)
			_, _ = buffer.Write(value)
		} else {
			_, _ = buffer.Write(value)
			_, _ = buffer.Write(key)
		}
	}

	return buffer.Bytes(), nil
}

func readOnceResponse(
	reader io.Reader,
	framer mrc.FramerConfig,
) (*wireResponse, error) {
	header := make([]byte, int(framer.HeaderLength))

	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}

	response := &wireResponse{
		opcode:  header[int(framer.OpcodePos)-1],
		version: header[int(framer.VersionPos)-1],
	}

	routeLength := int(header[int(framer.RouteLenPos)-1])
	optionCount := header[int(framer.OptionsCountPos)-1]

	suffixStart := len(header) - reservedSuffixSize

	optionsLength, err := getOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.OptionsLenOrder,
	)
	if err != nil {
		return nil, err
	}

	payloadLength, err := getOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.PayloadLenOrder,
	)
	if err != nil {
		return nil, err
	}

	response.reqID, err = getOrderedUint32(
		header,
		suffixStart,
		framer.BigBytesConfig.ReqIDOrder,
	)
	if err != nil {
		return nil, err
	}

	bodyLength := uint64(routeLength) +
		uint64(optionsLength) +
		uint64(payloadLength)

	if bodyLength > uint64(framer.MaxMessageLength) {
		return nil, fmt.Errorf("response exceeds maximum message length")
	}

	body := make([]byte, int(bodyLength))

	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}

	var (
		offset      int
		optionBytes []byte
	)

	// Response body contains route, options and payload.
	for order := uint8(1); order <= 3; order++ {
		switch {
		case framer.RouteOrder == order:
			end := offset + routeLength
			response.route = string(body[offset:end])
			offset = end

		case framer.OptionsOrder == order:
			end := offset + int(optionsLength)
			optionBytes = body[offset:end]
			offset = end

		case framer.PayloadOrder == order:
			end := offset + int(payloadLength)
			response.payload = body[offset:end]
			offset = end
		}
	}

	if offset != len(body) {
		return nil, fmt.Errorf("unexpected response body length")
	}

	response.options, err = decodeOptions(
		optionBytes,
		optionCount,
		framer.OptionsKeyFirst,
	)
	if err != nil {
		return nil, fmt.Errorf("decode response options: %w", err)
	}

	return response, nil
}

func decodeOptions(
	data []byte,
	count uint8,
	keyFirst bool,
) ([]wireOption, error) {
	if count == 0 {
		if len(data) != 0 {
			return nil, fmt.Errorf("unexpected option data")
		}
		return nil, nil
	}

	result := make([]wireOption, 0, int(count))
	offset := 0

	for i := 0; i < int(count); i++ {
		if len(data)-offset < 4 {
			return nil, fmt.Errorf("incomplete option header")
		}

		keyLength := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		valueLength := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))
		offset += 4

		if keyLength == 0 || valueLength == 0 {
			return nil, fmt.Errorf("empty option key or value")
		}

		if len(data)-offset < keyLength+valueLength {
			return nil, fmt.Errorf("incomplete option value")
		}

		var key, value []byte

		if keyFirst {
			key = data[offset : offset+keyLength]
			offset += keyLength

			value = data[offset : offset+valueLength]
			offset += valueLength
		} else {
			value = data[offset : offset+valueLength]
			offset += valueLength

			key = data[offset : offset+keyLength]
			offset += keyLength
		}

		result = append(result, wireOption{
			key:   string(key),
			value: string(value),
		})
	}

	if offset != len(data) {
		return nil, fmt.Errorf("trailing bytes in options")
	}

	return result, nil
}

func putOrderedUint32(
	header []byte,
	suffixStart int,
	order uint8,
	value uint32,
) error {
	if order < 1 || order > 3 {
		return fmt.Errorf("invalid uint32 field order: %d", order)
	}

	offset := suffixStart + (int(order)-1)*4
	binary.BigEndian.PutUint32(header[offset:offset+4], value)

	return nil
}

func getOrderedUint32(
	header []byte,
	suffixStart int,
	order uint8,
) (uint32, error) {
	if order < 1 || order > 3 {
		return 0, fmt.Errorf("invalid uint32 field order: %d", order)
	}

	offset := suffixStart + (int(order)-1)*4

	return binary.BigEndian.Uint32(header[offset : offset+4]), nil
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}

func validateFramer(framer mrc.FramerConfig) error {
	headerLength := int(framer.HeaderLength)

	if headerLength < 17 {
		return fmt.Errorf("header length must be at least 17")
	}

	if framer.MaxMessageLength == 0 {
		return fmt.Errorf("maximum message length must be positive")
	}

	maxPosition := headerLength - reservedSuffixSize

	positions := []uint8{
		framer.OpcodePos,
		framer.VersionPos,
		framer.RouteLenPos,
		framer.OptionsCountPos,
	}

	seenPositions := make(map[uint8]struct{}, len(positions))

	for _, position := range positions {
		if position == 0 || int(position) > maxPosition {
			return fmt.Errorf("invalid header field position: %d", position)
		}

		if _, exists := seenPositions[position]; exists {
			return fmt.Errorf("duplicate header field position: %d", position)
		}

		seenPositions[position] = struct{}{}
	}

	orders := []uint8{
		framer.RouteOrder,
		framer.OptionsOrder,
		framer.PayloadOrder,
	}

	seenOrders := make(map[uint8]struct{}, len(orders))

	for _, order := range orders {
		if order < 1 || order > 3 {
			return fmt.Errorf("invalid body section order: %d", order)
		}

		if _, exists := seenOrders[order]; exists {
			return fmt.Errorf("duplicate body section order: %d", order)
		}

		seenOrders[order] = struct{}{}
	}

	bigOrders := []uint8{
		framer.BigBytesConfig.OptionsLenOrder,
		framer.BigBytesConfig.PayloadLenOrder,
		framer.BigBytesConfig.ReqIDOrder,
	}

	seenBigOrders := make(map[uint8]struct{}, len(bigOrders))

	for _, order := range bigOrders {
		if order < 1 || order > 3 {
			return fmt.Errorf("invalid big bytes order: %d", order)
		}

		if _, exists := seenBigOrders[order]; exists {
			return fmt.Errorf("duplicate big bytes order: %d", order)
		}

		seenBigOrders[order] = struct{}{}
	}

	return nil
}
