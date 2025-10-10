package out

import (
	"encoding/json"
	"fmt"
	"net"
	"time"

	"custom-file-transfer-protocol/internal/client/model"
)

// TCPConnector управляет соединением с сервером
type TCPConnector struct {
	ServerAddr string
	conn       net.Conn
}

func NewTCPConnector(serverAddr string) *TCPConnector {
	return &TCPConnector{ServerAddr: serverAddr}
}

// Connect устанавливает соединение с сервером
func (c *TCPConnector) Connect() error {
	conn, err := net.DialTimeout("tcp", c.ServerAddr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	c.conn = conn
	return nil
}

// Close закрывает соединение
func (c *TCPConnector) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// SendFileInfo отправляет метаданные файла
func (c *TCPConnector) SendFileInfo(fileName string, fileSize int64) error {
	req := model.FileInfoRequest{
		Type:     "file_info",
		FileName: fileName,
		FileSize: fileSize,
	}
	return json.NewEncoder(c.conn).Encode(req)
}

// SendStartTransfer отправляет команду начала передачи
func (c *TCPConnector) SendStartTransfer(port int) error {
	req := model.StartTransferRequest{
		Type: "start_transfer",
		Port: port,
	}
	return json.NewEncoder(c.conn).Encode(req)
}

// SendEndTransfer отправляет команду завершения передачи
func (c *TCPConnector) SendEndTransfer() error {
	req := model.EndTransferRequest{
		Type: "end_transfer",
	}
	return json.NewEncoder(c.conn).Encode(req)
}

// ReceiveResponse получает ответ от сервера
func (c *TCPConnector) ReceiveResponse() (*model.Response, error) {
	var resp model.Response
	if err := json.NewDecoder(c.conn).Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to receive response: %w", err)
	}
	return &resp, nil
}

// LocalAddr возвращает локальный адрес соединения
func (c *TCPConnector) LocalAddr() net.Addr {
	if c.conn != nil {
		return c.conn.LocalAddr()
	}
	return nil
}
