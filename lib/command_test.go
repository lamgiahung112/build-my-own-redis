package lib

import (
	"bytes"
	"math/big"
	"testing"
)

// ============================================================================
// GetCommand Tests
// ============================================================================

func TestGetCommand_Type(t *testing.T) {
	cmd := NewGetCommand([]byte("mykey"))
	if cmd.Type() != CommandTypeGet {
		t.Errorf("expected CommandTypeGet, got %v", cmd.Type())
	}
}

func TestGetCommand_Key(t *testing.T) {
	key := []byte("mykey")
	cmd := NewGetCommand(key)
	if !bytes.Equal(cmd.Key(), key) {
		t.Errorf("expected key %q, got %q", key, cmd.Key())
	}
}

func TestGetCommand_MarshalUnmarshal(t *testing.T) {
	tests := []struct {
		name string
		key  []byte
	}{
		{"simple key", []byte("mykey")},
		{"empty key", []byte("")},
		{"key with spaces", []byte("my key with spaces")},
		{"key with special chars", []byte("key:with:colons")},
		{"binary key", []byte{0x00, 0x01, 0x02, 0xff}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := NewGetCommand(tt.key)

			data, err := original.Marshal()
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			unmarshaled := &GetCommand{}
			err = unmarshaled.Unmarshal(data)
			if err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			if !bytes.Equal(original.Key(), unmarshaled.Key()) {
				t.Errorf("key mismatch: expected %q, got %q", original.Key(), unmarshaled.Key())
			}
		})
	}
}

func TestGetCommand_UnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"empty data", []byte{}},
		{"wrong command type", []byte{byte(CommandTypeSet)}},
		{"incomplete bulk string", []byte{byte(CommandTypeGet), '$', '5', '\r', '\n', 'a', 'b'}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &GetCommand{}
			err := cmd.Unmarshal(tt.data)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

// ============================================================================
// SetCommand Tests
// ============================================================================

func TestSetCommand_Type(t *testing.T) {
	cmd := NewSetCommand([]byte("mykey"), NewSimpleStringValue("myvalue"))
	if cmd.Type() != CommandTypeSet {
		t.Errorf("expected CommandTypeSet, got %v", cmd.Type())
	}
}

func TestSetCommand_KeyAndValue(t *testing.T) {
	key := []byte("mykey")
	value := NewSimpleStringValue("myvalue")
	cmd := NewSetCommand(key, value)

	if !bytes.Equal(cmd.Key(), key) {
		t.Errorf("expected key %q, got %q", key, cmd.Key())
	}

	str, err := cmd.Value().String()
	if err != nil {
		t.Fatalf("Value().String() failed: %v", err)
	}
	if str != "myvalue" {
		t.Errorf("expected value 'myvalue', got %q", str)
	}
}

func TestSetCommand_MarshalUnmarshal(t *testing.T) {
	tests := []struct {
		name  string
		key   []byte
		value *Value
	}{
		{
			name:  "simple string value",
			key:   []byte("key1"),
			value: NewSimpleStringValue("hello"),
		},
		{
			name:  "bulk string value",
			key:   []byte("key2"),
			value: NewBulkStringValue([]byte("bulk data")),
		},
		{
			name:  "integer value",
			key:   []byte("key3"),
			value: NewIntegerValue(42),
		},
		{
			name:  "negative integer value",
			key:   []byte("key4"),
			value: NewIntegerValue(-100),
		},
		{
			name:  "boolean true value",
			key:   []byte("key5"),
			value: NewBooleanValue(true),
		},
		{
			name:  "boolean false value",
			key:   []byte("key6"),
			value: NewBooleanValue(false),
		},
		{
			name:  "null value",
			key:   []byte("key7"),
			value: NewNullValue(),
		},
		{
			name:  "double value",
			key:   []byte("key8"),
			value: NewDoubleValue(3.14159),
		},
		{
			name:  "big int value",
			key:   []byte("key9"),
			value: NewBigIntValue(big.NewInt(9223372036854775807)),
		},
		{
			name:  "error value",
			key:   []byte("key10"),
			value: NewSimpleErrorValue("ERR something went wrong"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := NewSetCommand(tt.key, tt.value)

			data, err := original.Marshal()
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			unmarshaled := &SetCommand{}
			err = unmarshaled.Unmarshal(data)
			if err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			if !bytes.Equal(original.Key(), unmarshaled.Key()) {
				t.Errorf("key mismatch: expected %q, got %q", original.Key(), unmarshaled.Key())
			}

			// Compare serialized values
			origResp, _ := original.Value().ToRESP()
			unmarshaledResp, _ := unmarshaled.Value().ToRESP()
			if !bytes.Equal(origResp, unmarshaledResp) {
				t.Errorf("value mismatch: expected %q, got %q", origResp, unmarshaledResp)
			}
		})
	}
}

func TestSetCommand_UnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"empty data", []byte{}},
		{"wrong command type", []byte{byte(CommandTypeGet)}},
		{"missing value", append([]byte{byte(CommandTypeSet)}, []byte("$3\r\nkey\r\n")...)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &SetCommand{}
			err := cmd.Unmarshal(tt.data)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

// ============================================================================
// DelCommand Tests
// ============================================================================

func TestDelCommand_Type(t *testing.T) {
	cmd := NewDelCommand([]byte("mykey"))
	if cmd.Type() != CommandTypeDel {
		t.Errorf("expected CommandTypeDel, got %v", cmd.Type())
	}
}

func TestDelCommand_Key(t *testing.T) {
	key := []byte("mykey")
	cmd := NewDelCommand(key)
	if !bytes.Equal(cmd.Key(), key) {
		t.Errorf("expected key %q, got %q", key, cmd.Key())
	}
}

func TestDelCommand_MarshalUnmarshal(t *testing.T) {
	tests := []struct {
		name string
		key  []byte
	}{
		{"simple key", []byte("mykey")},
		{"empty key", []byte("")},
		{"key with spaces", []byte("my key with spaces")},
		{"key with special chars", []byte("key:with:colons")},
		{"unicode key", []byte("キー")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := NewDelCommand(tt.key)

			data, err := original.Marshal()
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			unmarshaled := &DelCommand{}
			err = unmarshaled.Unmarshal(data)
			if err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			if !bytes.Equal(original.Key(), unmarshaled.Key()) {
				t.Errorf("key mismatch: expected %q, got %q", original.Key(), unmarshaled.Key())
			}
		})
	}
}

func TestDelCommand_UnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"empty data", []byte{}},
		{"wrong command type", []byte{byte(CommandTypeSet)}},
		{"incomplete bulk string", []byte{byte(CommandTypeDel), '$', '5', '\r', '\n', 'a'}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &DelCommand{}
			err := cmd.Unmarshal(tt.data)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

// ============================================================================
// SetWithExpCommand Tests
// ============================================================================

func TestSetWithExpCommand_Type(t *testing.T) {
	cmd := NewSetWithExpCommand([]byte("mykey"), 3600, NewSimpleStringValue("myvalue"))
	if cmd.Type() != CommandTypeSetWithExp {
		t.Errorf("expected CommandTypeSetWithExp, got %v", cmd.Type())
	}
}

func TestSetWithExpCommand_Fields(t *testing.T) {
	key := []byte("mykey")
	exp := int64(3600)
	value := NewSimpleStringValue("myvalue")
	cmd := NewSetWithExpCommand(key, exp, value)

	if !bytes.Equal(cmd.Key(), key) {
		t.Errorf("expected key %q, got %q", key, cmd.Key())
	}

	if cmd.Exp() != exp {
		t.Errorf("expected exp %d, got %d", exp, cmd.Exp())
	}

	str, err := cmd.Value().String()
	if err != nil {
		t.Fatalf("Value().String() failed: %v", err)
	}
	if str != "myvalue" {
		t.Errorf("expected value 'myvalue', got %q", str)
	}
}

func TestSetWithExpCommand_MarshalUnmarshal(t *testing.T) {
	tests := []struct {
		name  string
		key   []byte
		exp   int64
		value *Value
	}{
		{
			name:  "simple string with positive exp",
			key:   []byte("key1"),
			exp:   3600,
			value: NewSimpleStringValue("hello"),
		},
		{
			name:  "bulk string with zero exp",
			key:   []byte("key2"),
			exp:   0,
			value: NewBulkStringValue([]byte("bulk data")),
		},
		{
			name:  "integer value with large exp",
			key:   []byte("key3"),
			exp:   9999999999,
			value: NewIntegerValue(42),
		},
		{
			name:  "negative exp",
			key:   []byte("key4"),
			exp:   -1,
			value: NewBooleanValue(true),
		},
		{
			name:  "double value",
			key:   []byte("key5"),
			exp:   60,
			value: NewDoubleValue(2.71828),
		},
		{
			name:  "null value",
			key:   []byte("key6"),
			exp:   120,
			value: NewNullValue(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := NewSetWithExpCommand(tt.key, tt.exp, tt.value)

			data, err := original.Marshal()
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			unmarshaled := &SetWithExpCommand{}
			err = unmarshaled.Unmarshal(data)
			if err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			if !bytes.Equal(original.Key(), unmarshaled.Key()) {
				t.Errorf("key mismatch: expected %q, got %q", original.Key(), unmarshaled.Key())
			}

			if original.Exp() != unmarshaled.Exp() {
				t.Errorf("exp mismatch: expected %d, got %d", original.Exp(), unmarshaled.Exp())
			}

			// Compare serialized values
			origResp, _ := original.Value().ToRESP()
			unmarshaledResp, _ := unmarshaled.Value().ToRESP()
			if !bytes.Equal(origResp, unmarshaledResp) {
				t.Errorf("value mismatch: expected %q, got %q", origResp, unmarshaledResp)
			}
		})
	}
}

func TestSetWithExpCommand_UnmarshalErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"empty data", []byte{}},
		{"wrong command type", []byte{byte(CommandTypeGet)}},
		{"missing exp and value", append([]byte{byte(CommandTypeSetWithExp)}, []byte("$3\r\nkey\r\n")...)},
		{"missing value", append([]byte{byte(CommandTypeSetWithExp)}, []byte("$3\r\nkey\r\n:100\r\n")...)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &SetWithExpCommand{}
			err := cmd.Unmarshal(tt.data)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

// ============================================================================
// Command Interface Tests
// ============================================================================

func TestCommandInterface(t *testing.T) {
	// Verify all commands implement the Command interface
	var _ Command = &GetCommand{}
	var _ Command = &SetCommand{}
	var _ Command = &DelCommand{}
	var _ Command = &SetWithExpCommand{}
}

func TestCommandTypes(t *testing.T) {
	tests := []struct {
		name     string
		cmd      Command
		expected CommandType
	}{
		{"GetCommand", NewGetCommand([]byte("key")), CommandTypeGet},
		{"SetCommand", NewSetCommand([]byte("key"), NewSimpleStringValue("val")), CommandTypeSet},
		{"DelCommand", NewDelCommand([]byte("key")), CommandTypeDel},
		{"SetWithExpCommand", NewSetWithExpCommand([]byte("key"), 60, NewSimpleStringValue("val")), CommandTypeSetWithExp},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cmd.Type() != tt.expected {
				t.Errorf("expected type %v, got %v", tt.expected, tt.cmd.Type())
			}
		})
	}
}

