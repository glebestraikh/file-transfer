package out

import (
	"encoding/json"
	"log"
	"net"

	"custom-file-transfer-protocol/internal/server/model"
)

// ResponseWriter отправляет ответы клиентам
type ResponseWriter struct{}

func NewResponseWriter() *ResponseWriter {
	return &ResponseWriter{}
}

// WriteSuccess отправляет успешный ответ
func (w *ResponseWriter) WriteSuccess(conn net.Conn, message string) {
	resp := model.Response{
		Type:    "success",
		Message: message,
	}
	w.write(conn, resp)
}

// WriteSuccessWithRename отправляет успешный ответ с новым именем файла
func (w *ResponseWriter) WriteSuccessWithRename(conn net.Conn, newFileName string) {
	resp := model.Response{
		Type:     "success",
		Message:  "File name changed due to conflict",
		FileName: newFileName,
	}
	w.write(conn, resp)
}

// WriteError отправляет ответ об ошибке
func (w *ResponseWriter) WriteError(conn net.Conn, message string) {
	resp := model.Response{
		Type:    "error",
		Message: message,
	}
	w.write(conn, resp)
}

func (w *ResponseWriter) write(conn net.Conn, resp model.Response) {
	if err := json.NewEncoder(conn).Encode(resp); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}
