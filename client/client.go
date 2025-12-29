package client

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"

	"github.com/lamgiahung112/build-my-own-redis/lib"
)

type Client struct {
	addr string
	conn net.Conn
	mu   sync.Mutex
}

func NewClient(host string, port int) *Client {
	return &Client{
		addr: net.JoinHostPort(host, strconv.Itoa(port)),
	}
}

func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return nil
	}

	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return fmt.Errorf("error connecting to server: %v", err)
	}

	c.conn = conn
	return nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}

	err := c.conn.Close()
	c.conn = nil
	return err
}

func (c *Client) ensureConnected() error {
	if c.conn == nil {
		return c.Connect()
	}
	return nil
}

func (c *Client) sendCommand(cmd lib.Command) (*lib.Value, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnected(); err != nil {
		return nil, err
	}

	data, err := cmd.Marshal()
	if err != nil {
		return nil, fmt.Errorf("error marshaling command: %v", err)
	}

	_, err = c.conn.Write(data)
	if err != nil {
		c.conn.Close()
		c.conn = nil
		return nil, fmt.Errorf("error sending command: %v", err)
	}

	resp, err := readRESPResponse(c.conn)
	if err != nil {
		c.conn.Close()
		c.conn = nil
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	val, err := lib.NewValueFrom(resp)
	if err != nil {
		return nil, fmt.Errorf("error deserializing response: %v", err)
	}

	return val, nil
}

func (c *Client) Set(key []byte, value *lib.Value) error {
	cmd := lib.NewSetCommand(key, value)
	val, err := c.sendCommand(cmd)
	if err != nil {
		return fmt.Errorf("set failed: %v", err)
	}

	if val.Err() != nil {
		return fmt.Errorf("set failed: %v", val.Err())
	}

	return nil
}

func (c *Client) Get(key []byte) (*lib.Value, error) {
	cmd := lib.NewGetCommand(key)
	val, err := c.sendCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("get failed: %v", err)
	}

	if val.Err() != nil {
		return nil, fmt.Errorf("get failed: %v", val.Err())
	}

	if val.IsNull() {
		return nil, nil
	}

	return val, nil
}

func (c *Client) Del(key []byte) (int64, error) {
	cmd := lib.NewDelCommand(key)
	val, err := c.sendCommand(cmd)
	if err != nil {
		return 0, fmt.Errorf("del failed: %v", err)
	}

	if val.Err() != nil {
		return 0, fmt.Errorf("del failed: %v", val.Err())
	}

	count, err := val.Int64()
	if err != nil {
		return 0, fmt.Errorf("del failed: unexpected response type: %v", err)
	}

	return count, nil
}

func (c *Client) SetWithExp(key []byte, exp int64, value *lib.Value) error {
	cmd := lib.NewSetWithExpCommand(key, exp, value)
	val, err := c.sendCommand(cmd)
	if err != nil {
		return fmt.Errorf("setex failed: %v", err)
	}

	if val.Err() != nil {
		return fmt.Errorf("setex failed: %v", val.Err())
	}

	return nil
}

func (c *Client) Ping() error {
	return c.ensureConnected()
}

func readRESPResponse(conn net.Conn) ([]byte, error) {
	var buf bytes.Buffer
	temp := make([]byte, 1)

	n, err := conn.Read(temp)
	if err != nil {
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

				remaining := length + 2 - (len(data) - firstCRLF - 2)
				if remaining > 0 {
					moreData := make([]byte, remaining)
					totalRead := 0
					for totalRead < remaining {
						n, err := conn.Read(moreData[totalRead:])
						if err != nil {
							return nil, err
						}
						totalRead += n
					}
					buf.Write(moreData)
				}
				return buf.Bytes(), nil
			}

			if buf.Len() > 10240 {
				return nil, fmt.Errorf("response too large")
			}
		}
	}

	return nil, fmt.Errorf("unknown RESP type: %c", firstByte)
}
