package lib

type CommandType byte

const (
	CommandTypeSet CommandType = iota + 1
	CommandTypeGet
	CommandTypeDel
	CommandTypeSetWithExp
)

type Command interface {
	Type() CommandType
	Marshal() ([]byte, error)
	Unmarshal(data []byte) error
}
