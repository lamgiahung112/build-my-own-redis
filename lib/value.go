package lib

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"
)

type Value struct {
	val     interface{}
	valType datatype
}

func (v *Value) ToRESP() ([]byte, error) {
	var str strings.Builder

	switch v.valType {
	case simpleStringDatatype, simpleErrorDatatype:
		str.WriteByte(firstByteMap[v.valType])
		str.WriteString(v.val.(string))
		str.Write([]byte{cr, lf})
	case integerDatatype:
		str.WriteByte(firstByteMap[v.valType])
		str.WriteString(strconv.FormatInt(v.val.(int64), 10))
		str.Write([]byte{cr, lf})
	case bulkStringDatatype:
		dataStr := v.val.([]byte)
		dataLen := len(dataStr)
		dataLenAsString := strconv.FormatInt(int64(dataLen), 10)

		str.WriteByte(firstByteMap[v.valType])
		str.WriteString(dataLenAsString)
		str.Write([]byte{cr, lf})
		str.Write(dataStr)
		str.Write([]byte{cr, lf})
	case nullDatatype:
		str.WriteByte(firstByteMap[v.valType])
		str.Write([]byte{cr, lf})
	case booleanDatatype:
		str.WriteByte(firstByteMap[v.valType])

		if v.val.(bool) == true {
			str.WriteByte('t')
		} else {
			str.WriteByte('f')
		}
		str.Write([]byte{cr, lf})
	case doubleDatatype:
		data := v.val.(float64)

		str.WriteByte(firstByteMap[v.valType])
		switch {
		case math.IsInf(data, 1):
			str.WriteString("inf")
		case math.IsInf(data, -1):
			str.WriteString("-inf")
		case math.IsNaN(data):
			str.WriteString("nan")
		default:
			str.WriteString(strconv.FormatFloat(data, 'g', -1, 64))
		}
		str.Write([]byte{cr, lf})
	case bigNumberDatatype:
		data := v.val.(*big.Int)

		str.WriteByte(firstByteMap[v.valType])
		str.WriteString(data.String())
		str.Write([]byte{cr, lf})
	}

	return []byte(str.String()), nil
}

func NewValueFrom(resp []byte) (*Value, error) {
	if len(resp) < 3 {
		return nil, fmt.Errorf("incomplete RESP string")
	}
	if resp[len(resp)-2] != cr || resp[len(resp)-1] != lf {
		return nil, fmt.Errorf("invalid end of RESP string")
	}

	dataType := dataTypeMap[resp[0]]

	buf := bytes.NewBuffer(resp[1:])
	switch dataType {
	case simpleStringDatatype:
		return newSimpleStringValueFrom(buf, simpleStringDatatype)
	case simpleErrorDatatype:
		return newSimpleStringValueFrom(buf, simpleErrorDatatype)
	case integerDatatype:
		return newIntegerValueFrom(buf)
	case bulkStringDatatype:
		return newBulkStringValueFrom(buf)
	case nullDatatype:
		return newNullValueFrom(buf)
	case booleanDatatype:
		return newBooleanValueFrom(buf)
	case doubleDatatype:
		return newDoubleValueFrom(buf)
	case bigNumberDatatype:
		return newBigIntValueFrom(buf)
	default:
		return nil, fmt.Errorf("invalid data type of RESP string")
	}
}

func NewValueFromBuffer(buf *bytes.Buffer) (*Value, error) {
	typeByte, err := buf.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("cannot read type byte: %w", err)
	}

	dataType, ok := dataTypeMap[typeByte]
	if !ok {
		return nil, fmt.Errorf("invalid data type byte: %d", typeByte)
	}

	switch dataType {
	case simpleStringDatatype:
		return newSimpleStringValueFrom(buf, simpleStringDatatype)
	case simpleErrorDatatype:
		return newSimpleStringValueFrom(buf, simpleErrorDatatype)
	case integerDatatype:
		return newIntegerValueFrom(buf)
	case bulkStringDatatype:
		return newBulkStringValueFrom(buf)
	case nullDatatype:
		return newNullValueFrom(buf)
	case booleanDatatype:
		return newBooleanValueFrom(buf)
	case doubleDatatype:
		return newDoubleValueFrom(buf)
	case bigNumberDatatype:
		return newBigIntValueFrom(buf)
	default:
		return nil, fmt.Errorf("invalid data type of RESP string")
	}
}

func (v *Value) String() (string, error) {
	if v.valType != simpleStringDatatype && v.valType != simpleErrorDatatype && v.valType != bulkStringDatatype {
		return "", fmt.Errorf("value is not a string")
	}

	if v.valType == bulkStringDatatype {
		return string(v.val.([]byte)), nil
	}

	return v.val.(string), nil
}

func (v *Value) Bool() (bool, error) {
	if v.valType != booleanDatatype {
		return false, fmt.Errorf("value is not a boolean")
	}
	return v.val.(bool), nil
}

func (v *Value) Err() error {
	if v.valType != simpleErrorDatatype {
		return nil
	}
	return errors.New(v.val.(string))
}

func (v *Value) Int64() (int64, error) {
	if v.valType != integerDatatype {
		return 0, fmt.Errorf("value is not an integer")
	}
	return v.val.(int64), nil
}

func (v *Value) IsNull() bool {
	return v.valType == nullDatatype
}

func (v *Value) Float64() (float64, error) {
	if v.valType != doubleDatatype {
		return 0, fmt.Errorf("value is not a double")
	}
	return v.val.(float64), nil
}

func (v *Value) BigInt() (*big.Int, error) {
	if v.valType != bigNumberDatatype {
		return nil, fmt.Errorf("value is not a big number")
	}
	return v.val.(*big.Int), nil
}

func NewSimpleStringValue(data string) *Value {
	return &Value{val: data, valType: simpleStringDatatype}
}

func NewSimpleErrorValue(data string) *Value {
	return &Value{val: data, valType: simpleErrorDatatype}
}

func NewIntegerValue(data int64) *Value {
	return &Value{val: data, valType: integerDatatype}
}

func NewBulkStringValue(data []byte) *Value {
	return &Value{val: data, valType: bulkStringDatatype}
}

func NewNullValue() *Value {
	return &Value{val: nil, valType: nullDatatype}
}

func NewBooleanValue(data bool) *Value {
	return &Value{val: data, valType: booleanDatatype}
}

func NewDoubleValue(data float64) *Value {
	return &Value{val: data, valType: doubleDatatype}
}

func NewBigIntValue(data *big.Int) *Value {
	return &Value{val: data, valType: bigNumberDatatype}
}

func newSimpleStringValueFrom(buf *bytes.Buffer, dataType datatype) (*Value, error) {
	str := strings.Builder{}

	for {
		data, err := peakNextByte(buf)
		if err != nil {
			return nil, err
		}

		if data == cr {
			nextByte, err := peakNextByte(buf)
			if err != nil {
				return nil, err
			}

			if nextByte == lf {
				break
			} else {
				return nil, fmt.Errorf("invalid byte: %v", data)
			}
		}

		str.WriteByte(data)
	}
	return &Value{
		val:     str.String(),
		valType: dataType,
	}, nil
}

func newIntegerValueFrom(buf *bytes.Buffer) (*Value, error) {
	str := strings.Builder{}

	isFirstByte := true
	for {
		data, err := peakNextByte(buf)
		if err != nil {
			return nil, err
		}

		if data == cr {
			nextByte, err := peakNextByte(buf)
			if err != nil {
				return nil, err
			}

			if nextByte == lf {
				break
			} else {
				return nil, fmt.Errorf("invalid byte: %v", data)
			}
		}

		isDigit := data >= '0' && data <= '9'

		if isFirstByte && !isDigit {
			isFirstByte = false

			if data != '+' && data != '-' {
				return nil, fmt.Errorf("invalid byte: %v", data)
			}

			str.WriteByte(data)
			continue
		}

		if !isDigit {
			return nil, fmt.Errorf("invalid byte: %v", data)
		}

		str.WriteByte(data)
	}

	integer, err := strconv.ParseInt(str.String(), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing integer Value: %w", err)
	}

	return &Value{
		val:     integer,
		valType: integerDatatype,
	}, nil
}

func newBulkStringValueFrom(buf *bytes.Buffer) (*Value, error) {
	strLen, err := newIntegerValueFrom(buf)
	if err != nil {
		return nil, fmt.Errorf("invalid length for bulk string: %w", err)
	}

	if strLen.val.(int64) < 0 {
		return nil, fmt.Errorf("invalid length for bulk string: %v", strLen)
	}

	data := make([]byte, strLen.val.(int64))

	bytesRead, err := buf.Read(data)
	if err != nil {
		return nil, fmt.Errorf("error reading bulk string data: %w", err)
	}
	if int64(bytesRead) != strLen.val.(int64) {
		return nil, fmt.Errorf("invalid length for bulk string: expected %v, got %v", strLen.val, bytesRead)
	}

	nextByte, err := peakNextByte(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading end of bulk string: %w", err)
	}
	if nextByte != cr {
		return nil, fmt.Errorf("invalid end of bulk string: expected CRLF, got %v", nextByte)
	}

	nextByte, err = peakNextByte(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading bulk string data: %w", err)
	}
	if nextByte != lf {
		return nil, fmt.Errorf("invalid end of bulk string: expected CRLF, got %v", nextByte)
	}

	return &Value{
		val:     data,
		valType: bulkStringDatatype,
	}, nil
}

func newNullValueFrom(buf *bytes.Buffer) (*Value, error) {
	data, err := io.ReadAll(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading null: %w", err)
	}

	if len(data) != 2 {
		return nil, fmt.Errorf("invalid length null Value: %v", len(data))
	}

	if data[0] != cr || data[1] != lf {
		return nil, fmt.Errorf("invalid null Value: %v", data)
	}

	return &Value{
		val:     nil,
		valType: nullDatatype,
	}, nil
}

func newBooleanValueFrom(buf *bytes.Buffer) (*Value, error) {
	data, err := peakNextByte(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading boolean Value: %w", err)
	}

	if data != 't' && data != 'f' {
		return nil, fmt.Errorf("invalid boolean Value: %v", data)
	}

	nextByte, err := peakNextByte(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading end of boolean Value: %w", err)
	}
	if nextByte != cr {
		return nil, fmt.Errorf("invalid end of boolean Value: expected CRLF got %v", nextByte)
	}

	nextByte, err = peakNextByte(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading end of boolean Value: %w", err)
	}
	if nextByte != lf {
		return nil, fmt.Errorf("invalid end of boolean Value: expected CRLF, got %v", nextByte)
	}

	return &Value{
		val:     data == 't',
		valType: booleanDatatype,
	}, nil
}

func newDoubleValueFrom(buf *bytes.Buffer) (*Value, error) {
	data, err := io.ReadAll(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading double Value: %w", err)
	}
	if len(data) <= 2 {
		return nil, fmt.Errorf("invalid length double Value: %v", len(data))
	}

	lastByte := data[len(data)-1]
	secondLastByte := data[len(data)-2]

	if secondLastByte != cr || lastByte != lf {
		return nil, fmt.Errorf("invalid end of double Value: expected CRLF got %v%v", secondLastByte, lastByte)
	}

	fl, err := strconv.ParseFloat(string(data[:len(data)-2]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid double Value: %w", err)
	}

	return &Value{
		val:     fl,
		valType: doubleDatatype,
	}, nil
}

func newBigIntValueFrom(buf *bytes.Buffer) (*Value, error) {
	data, err := io.ReadAll(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading bigint Value: %w", err)
	}

	if len(data) <= 2 {
		return nil, fmt.Errorf("invalid bigint Value: %v", data)
	}

	lastByte := data[len(data)-1]
	secondLastByte := data[len(data)-2]

	if secondLastByte != cr || lastByte != lf {
		return nil, fmt.Errorf("invalid end of bigint Value: expected CRLF got %v%v", secondLastByte, lastByte)
	}

	bigInt, ok := new(big.Int).SetString(string(data[:len(data)-2]), 10)
	if !ok {
		return nil, fmt.Errorf("invalid bigint Value: %v", data)
	}

	return &Value{
		val:     bigInt,
		valType: bigNumberDatatype,
	}, nil
}

func peakNextByte(buf *bytes.Buffer) (byte, error) {
	data, err := buf.ReadByte()
	if errors.Is(err, io.EOF) {
		return 0, errors.New("invalid end of RESP string")
	}
	if err != nil {
		return 0, fmt.Errorf("error reading byte: %w", err)
	}

	return data, nil
}
