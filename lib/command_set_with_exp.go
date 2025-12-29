package lib

import (
	"bytes"
	"fmt"
)

var _ Command = &SetWithExpCommand{}

type SetWithExpCommand struct {
	key   []byte
	exp   int64
	value *Value
}

func NewSetWithExpCommand(key []byte, exp int64, value *Value) *SetWithExpCommand {
	return &SetWithExpCommand{
		key:   key,
		exp:   exp,
		value: value,
	}
}

func (c *SetWithExpCommand) Type() CommandType {
	return CommandTypeSetWithExp
}

func (c *SetWithExpCommand) Key() []byte {
	return c.key
}

func (c *SetWithExpCommand) Value() *Value {
	return c.value
}

func (c *SetWithExpCommand) Exp() int64 {
	return c.exp
}

func (c *SetWithExpCommand) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)
	buf.WriteByte(byte(c.Type()))

	key, err := NewBulkStringValue(c.key).ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal key: %w", err)
	}
	buf.Write(key)

	exp, err := NewIntegerValue(c.exp).ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal exp: %w", err)
	}
	buf.Write(exp)

	value, err := c.value.ToRESP()
	if err != nil {
		return nil, fmt.Errorf("cannot marshal value: %w", err)
	}
	buf.Write(value)

	return buf.Bytes(), nil
}

func (c *SetWithExpCommand) Unmarshal(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("cannot unmarshal empty data")
	}

	cmdType := CommandType(data[0])
	if cmdType != CommandTypeSetWithExp {
		return fmt.Errorf("cannot unmarshal unknown command type %d", cmdType)
	}

	buf := bytes.NewBuffer(data[1:])
	key, err := NewValueFromBuffer(buf)
	if err != nil {
		return fmt.Errorf("cannot unmarshal key: %w", err)
	}

	exp, err := NewValueFromBuffer(buf)
	if err != nil {
		return fmt.Errorf("cannot unmarshal exp: %w", err)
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

	expVal, err := exp.Int64()
	if err != nil {
		return fmt.Errorf("exp is not an integer: %w", err)
	}
	c.exp = expVal

	c.value = value
	return nil
}
