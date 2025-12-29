package lib

import (
	"bytes"
	"fmt"
)

var _ Command = &GetCommand{}

type GetCommand struct {
	key []byte
}

func NewGetCommand(key []byte) *GetCommand {
	return &GetCommand{
		key: key,
	}
}

func (c *GetCommand) Type() CommandType {
	return CommandTypeGet
}

func (c *GetCommand) Key() []byte {
	return c.key
}

func (c *GetCommand) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)
	buf.WriteByte(byte(c.Type()))

	key, err := NewBulkStringValue(c.key).ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal key: %w", err)
	}
	buf.Write(key)

	return buf.Bytes(), nil
}

func (c *GetCommand) Unmarshal(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("cannot unmarshal empty data")
	}

	cmdType := CommandType(data[0])
	if cmdType != CommandTypeGet {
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
