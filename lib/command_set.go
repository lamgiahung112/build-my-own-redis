package lib

import (
	"bytes"
	"fmt"
)

var _ Command = &SetCommand{}

type SetCommand struct {
	key   []byte
	value *Value
}

func NewSetCommand(key []byte, val *Value) *SetCommand {
	return &SetCommand{
		key:   key,
		value: val,
	}
}

func (c *SetCommand) Type() CommandType {
	return CommandTypeSet
}

func (c *SetCommand) Key() []byte {
	return c.key
}

func (c *SetCommand) Value() *Value {
	return c.value
}

func (c *SetCommand) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)
	buf.WriteByte(byte(c.Type()))

	key, err := NewBulkStringValue(c.key).ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal key: %w", err)
	}
	buf.Write(key)

	value, err := c.value.ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal value: %w", err)
	}
	buf.Write(value)

	return buf.Bytes(), nil
}

func (c *SetCommand) Unmarshal(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("cannot unmarshal empty data")
	}

	cmdType := CommandType(data[0])
	if cmdType != CommandTypeSet {
		return fmt.Errorf("cannot unmarshal unknown command type %d", cmdType)
	}

	buf := bytes.NewBuffer(data[1:])
	key, err := NewValueFromBuffer(buf)
	if err != nil {
		return fmt.Errorf("cannot unmarshal key: %w", err)
	}

	value, err := NewValueFromBuffer(buf)
	if err != nil {
		return fmt.Errorf("cannot unmarshal value: %w", err)
	}

	keyBytes, err := key.String()
	if err != nil {
		return fmt.Errorf("key is not a string: %w", err)
	}
	c.key = []byte(keyBytes)
	c.value = value
	return nil
}
