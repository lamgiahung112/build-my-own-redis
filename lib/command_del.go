package lib

import (
	"bytes"
	"fmt"
)

var _ Command = &DelCommand{}

type DelCommand struct {
	key []byte
}

func NewDelCommand(key []byte) *DelCommand {
	return &DelCommand{
		key: key,
	}
}

func (c *DelCommand) Type() CommandType {
	return CommandTypeDel
}

func (c *DelCommand) Key() []byte {
	return c.key
}

func (c *DelCommand) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)
	buf.WriteByte(byte(c.Type()))

	key, err := NewBulkStringValue(c.key).ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal key: %w", err)
	}
	buf.Write(key)

	return buf.Bytes(), nil
}

func (c *DelCommand) Unmarshal(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("cannot unmarshal empty data")
	}

	cmdType := CommandType(data[0])
	if cmdType != CommandTypeDel {
		return fmt.Errorf("cannot unmarshal unknown command type %d", cmdType)
	}

	buf := bytes.NewBuffer(data[1:])
	key, err := NewValueFromBuffer(buf)
	if err != nil {
		return fmt.Errorf("cannot unmarshal key: %w", err)
	}

	keyBytes, err := key.String()
	if err != nil {
		return fmt.Errorf("key is not a string: %w", err)
	}
	c.key = []byte(keyBytes)
	return nil
}
