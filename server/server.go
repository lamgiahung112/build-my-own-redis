package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/lamgiahung112/build-my-own-redis/lib"
)

type Server struct {
	listener *net.TCPListener

	lock    sync.Mutex
	dataMap map[string]*lib.Value
	expMap  map[string]int64
}

var (
	ErrInvalidCommand = errors.New("ERR invalid command")
	ErrFormatOutput   = errors.New("ERR format output failed")
)

func (srv *Server) Start(port int) error {
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{Port: port, IP: net.IPv4zero})
	if err != nil {
		return fmt.Errorf("error listening on port %d: %v", port, err)
	}

	srv.listener = listener
	srv.dataMap = make(map[string]*lib.Value)
	srv.expMap = make(map[string]int64)
	return nil
}

func (srv *Server) Close() error {
	return srv.listener.Close()
}

func (srv *Server) Serve(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		conn, err := srv.listener.AcceptTCP()
		if err != nil {
			if srv.listener == nil {
				return
			}
			fmt.Printf("error accepting connection: %v\n", err)
			continue
		}
			fmt.Printf("connection accepted: %v\n", conn.RemoteAddr().String())

			go func(tcpConn *net.TCPConn) {
				defer tcpConn.Close()
				srv.serveConn(tcpConn)
			}(conn)
		}
	}
}

func (srv *Server) serveConn(conn *net.TCPConn) {
	for {
		if err := srv.handleOneCommand(conn); err != nil {
			if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
				return
			}
			fmt.Printf("error handling command: %v\n", err)
			return
		}
	}
}

func (srv *Server) handleOneCommand(conn *net.TCPConn) error {
	cmdTypeBuf := make([]byte, 1)
	n, err := conn.Read(cmdTypeBuf)
	if err != nil {
		return err
	}
	if n != 1 {
		srv.writeError(conn, fmt.Errorf("error reading command type: expected 1 byte, got %d", n))
		return nil
	}

	commandByte := lib.CommandType(cmdTypeBuf[0])

	cmdData, err := srv.readCompleteCommand(conn, commandByte)
	if err != nil {
		srv.writeError(conn, fmt.Errorf("error reading command data: %v", err))
		return nil
	}

	fullCmd := make([]byte, 1+len(cmdData))
	fullCmd[0] = byte(commandByte)
	copy(fullCmd[1:], cmdData)

	switch commandByte {
	case lib.CommandTypeSet:
		srv.handleSet(conn, fullCmd)
	case lib.CommandTypeGet:
		srv.handleGet(conn, fullCmd)
	case lib.CommandTypeDel:
		srv.handleDel(conn, fullCmd)
	case lib.CommandTypeSetWithExp:
		srv.handleSetWithExp(conn, fullCmd)
	default:
		srv.writeError(conn, ErrInvalidCommand)
	}

	return nil
}

func (srv *Server) handleSet(conn *net.TCPConn, fullCmd []byte) {
	cmd := new(lib.SetCommand)
	if err := cmd.Unmarshal(fullCmd); err != nil {
		srv.writeError(conn, fmt.Errorf("%w: %v", ErrInvalidCommand, err))
		return
	}

	srv.lock.Lock()
	key := string(cmd.Key())
	srv.dataMap[key] = cmd.Value()
	delete(srv.expMap, key)
	srv.lock.Unlock()

	srv.writeOK(conn)
}

func (srv *Server) handleGet(conn *net.TCPConn, fullCmd []byte) {
	cmd := new(lib.GetCommand)
	if err := cmd.Unmarshal(fullCmd); err != nil {
		srv.writeError(conn, ErrInvalidCommand)
		return
	}

	key := string(cmd.Key())

	srv.lock.Lock()
	val := srv.dataMap[key]
	exp := srv.expMap[key]

	if exp != 0 && exp < time.Now().Unix() {
		delete(srv.dataMap, key)
		delete(srv.expMap, key)
		val = nil
	}
	srv.lock.Unlock()

	if val == nil {
		srv.writeNull(conn)
		return
	}

	resp, err := val.ToRESP()
	if err != nil {
		srv.writeError(conn, ErrFormatOutput)
		return
	}

	if _, err := conn.Write(resp); err != nil {
		fmt.Printf("error writing response: %v\n", err)
	}
}

func (srv *Server) handleDel(conn *net.TCPConn, fullCmd []byte) {
	cmd := new(lib.DelCommand)
	if err := cmd.Unmarshal(fullCmd); err != nil {
		srv.writeError(conn, ErrInvalidCommand)
		return
	}

	key := string(cmd.Key())

	srv.lock.Lock()
	_, existed := srv.dataMap[key]
	delete(srv.dataMap, key)
	delete(srv.expMap, key)
	srv.lock.Unlock()

	if existed {
		srv.writeInteger(conn, 1)
	} else {
		srv.writeInteger(conn, 0)
	}
}

func (srv *Server) handleSetWithExp(conn *net.TCPConn, fullCmd []byte) {
	cmd := new(lib.SetWithExpCommand)
	if err := cmd.Unmarshal(fullCmd); err != nil {
		srv.writeError(conn, ErrInvalidCommand)
		return
	}

	srv.lock.Lock()
	key := string(cmd.Key())
	srv.dataMap[key] = cmd.Value()
	srv.expMap[key] = time.Now().Unix() + cmd.Exp()
	srv.lock.Unlock()

	srv.writeOK(conn)
}

func (srv *Server) writeOK(conn *net.TCPConn) {
	responseMsg := lib.NewSimpleStringValue("OK")
	responseValue, err := responseMsg.ToRESP()
	if err != nil {
		fmt.Printf("error serializing OK response: %v\n", err)
		return
	}

	if _, err := conn.Write(responseValue); err != nil {
		fmt.Printf("error writing OK response: %v\n", err)
		return
	}
}

func (srv *Server) writeError(conn *net.TCPConn, err error) {
	responseErr := lib.NewSimpleErrorValue(err.Error())
	responseValue, err := responseErr.ToRESP()
	if err != nil {
		fmt.Printf("error serializing error response: %v\n", err)
		return
	}
	if _, err := conn.Write(responseValue); err != nil {
		fmt.Printf("error writing error response: %v\n", err)
		return
	}
}

func (srv *Server) writeNull(conn *net.TCPConn) {
	responseValue, err := lib.NewNullValue().ToRESP()
	if err != nil {
		fmt.Printf("error serializing null response: %v\n", err)
		return
	}
	if _, err := conn.Write(responseValue); err != nil {
		fmt.Printf("error writing null response: %v\n", err)
		return
	}
}

func (srv *Server) writeInteger(conn *net.TCPConn, val int64) {
	responseValue, err := lib.NewIntegerValue(val).ToRESP()
	if err != nil {
		fmt.Printf("error serializing integer response: %v\n", err)
		return
	}
	if _, err := conn.Write(responseValue); err != nil {
		fmt.Printf("error writing integer response: %v\n", err)
		return
	}
}

func (srv *Server) readCompleteRESPValue(conn *net.TCPConn) ([]byte, error) {
	var buf bytes.Buffer
	temp := make([]byte, 1)

	n, err := conn.Read(temp)
	if err != nil {
		if err == io.EOF && buf.Len() > 0 {
			return buf.Bytes(), nil
		}
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("no data read")
	}

	firstByte := temp[0]
	buf.WriteByte(firstByte)

	if firstByte == '+' || firstByte == '-' || firstByte == ':' ||
		firstByte == '#' || firstByte == ',' || firstByte == '(' || firstByte == '_' {
		for {
			n, err := conn.Read(temp)
			if err != nil {
				if err == io.EOF && buf.Len() > 0 {
					break
				}
				return nil, err
			}
			if n == 0 {
				continue
			}

			buf.WriteByte(temp[0])
			data := buf.Bytes()
			if len(data) >= 2 && data[len(data)-2] == '\r' && data[len(data)-1] == '\n' {
				return buf.Bytes(), nil
			}

			if buf.Len() > 10240 {
				return nil, fmt.Errorf("response too large")
			}
		}
		return buf.Bytes(), nil
	}

	if firstByte == '$' {
		for {
			n, err := conn.Read(temp)
			if err != nil {
				if err == io.EOF && buf.Len() > 0 {
					break
				}
				return nil, err
			}
			if n == 0 {
				continue
			}

			buf.WriteByte(temp[0])
			data := buf.Bytes()

			firstCRLF := bytes.Index(data, []byte("\r\n"))
			if firstCRLF > 0 {
				lengthStr := string(data[1:firstCRLF])
				var length int
				fmt.Sscanf(lengthStr, "%d", &length)
				if length == -1 {
					return buf.Bytes(), nil
				}
				expectedLen := firstCRLF + 2 + length + 2
				if len(data) >= expectedLen {
					return buf.Bytes()[:expectedLen], nil
				}
			}

			if buf.Len() > 10240 {
				return nil, fmt.Errorf("response too large")
			}
		}
		return buf.Bytes(), nil
	}

	return nil, fmt.Errorf("unknown RESP type: %c", firstByte)
}

func (srv *Server) readCompleteCommand(conn *net.TCPConn, cmdType lib.CommandType) ([]byte, error) {
	var result bytes.Buffer

	switch cmdType {
	case lib.CommandTypeGet, lib.CommandTypeDel:
		keyData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading key: %w", err)
		}
		result.Write(keyData)

	case lib.CommandTypeSet:
		keyData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading key: %w", err)
		}
		result.Write(keyData)

		valueData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading value: %w", err)
		}
		result.Write(valueData)

	case lib.CommandTypeSetWithExp:
		keyData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading key: %w", err)
		}
		result.Write(keyData)

		expData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading exp: %w", err)
		}
		result.Write(expData)

		valueData, err := srv.readCompleteRESPValue(conn)
		if err != nil {
			return nil, fmt.Errorf("error reading value: %w", err)
		}
		result.Write(valueData)

	default:
		return nil, fmt.Errorf("unknown command type: %d", cmdType)
	}

	return result.Bytes(), nil
}

