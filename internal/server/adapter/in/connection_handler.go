package in

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"custom-file-transfer-protocol/internal/server/adapter/out"
	"custom-file-transfer-protocol/internal/server/model"
	"custom-file-transfer-protocol/internal/server/service"
)

const readTimeout = time.Minute

// ConnectionHandler обрабатывает клиентские соединения
type ConnectionHandler struct {
	fileService     *service.FileService
	transferService *service.TransferService
	responder       *out.ResponseWriter
}

func NewConnectionHandler(fs *service.FileService, ts *service.TransferService) *ConnectionHandler {
	return &ConnectionHandler{
		fileService:     fs,
		transferService: ts,
		responder:       out.NewResponseWriter(),
	}
}

// Handle обрабатывает одно клиентское соединение
func (h *ConnectionHandler) Handle(conn net.Conn) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Printf("Failed to close connection: %v", err)
		}
	}(conn)

	session := &model.Session{
		ClientAddr: conn.RemoteAddr().String(),
		Stage:      model.StageFileInfo,
		StartTime:  time.Now(),
	}

	decoder := json.NewDecoder(conn)

	for {
		err := conn.SetReadDeadline(time.Now().Add(readTimeout))
		if err != nil {
			return
		}

		var msg map[string]interface{}
		if err := decoder.Decode(&msg); err != nil {
			log.Printf("[%s] Failed to decode message: %v", session.ClientAddr, err)
			h.responder.WriteError(conn, "Invalid message format")
			h.cleanup(session)
			return
		}

		msgType, ok := msg["type"].(string)
		if !ok {
			log.Printf("[%s] Missing or invalid 'type' field", session.ClientAddr)
			h.responder.WriteError(conn, "Missing 'type' field")
			h.cleanup(session)
			return
		}

		switch msgType {
		case "file_info":
			if !h.handleFileInfo(conn, msg, session) {
				h.cleanup(session)
				return
			}
		case "start_transfer":
			if !h.handleStartTransfer(conn, msg, session) {
				h.cleanup(session)
				return
			}
		case "end_transfer":
			success := h.handleEndTransfer(conn, session)
			h.cleanup(session)
			if !success {
				return
			}
			log.Printf("[%s] Session completed successfully", session.ClientAddr)
			return
		default:
			log.Printf("[%s] Unsupported message type: %s", session.ClientAddr, msgType)
			h.responder.WriteError(conn, fmt.Sprintf("Unsupported message type: %s", msgType))
			h.cleanup(session)
			return
		}
	}
}

func (h *ConnectionHandler) handleFileInfo(conn net.Conn, msg map[string]interface{}, session *model.Session) bool {
	if session.Stage != model.StageFileInfo {
		log.Printf("[%s] Unexpected message, expected stage: %s", session.ClientAddr, session.Stage)
		h.responder.WriteError(conn, fmt.Sprintf("Expected message type for stage: %s", session.Stage))
		return false
	}

	// Парсим запрос
	var req model.FileInfoRequest
	data, _ := json.Marshal(msg)
	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("[%s] Invalid file_info request: %v", session.ClientAddr, err)
		h.responder.WriteError(conn, "Invalid file_info request")
		return false
	}

	fileInfo := model.FileInfo{Name: req.FileName, Size: req.FileSize}

	// Валидируем
	if err := h.fileService.ValidateFileInfo(fileInfo); err != nil {
		log.Printf("[%s] Validation failed: %v", session.ClientAddr, err)
		h.responder.WriteError(conn, err.Error())
		return false
	}

	// Резервируем имя файла
	finalName, renamed := h.fileService.ReserveFileName(req.FileName)
	if renamed {
		log.Printf("[%s] File name conflict: %s -> %s", session.ClientAddr, req.FileName, finalName)
	}

	// Создаём файл
	path, err := h.fileService.CreateFile(finalName)
	if err != nil {
		h.fileService.ReleaseFileName(finalName)
		log.Printf("[%s] Failed to create file: %v", session.ClientAddr, err)
		h.responder.WriteError(conn, "Failed to create file")
		return false
	}

	session.FilePath = path
	session.ExpectedSize = req.FileSize
	session.FileCreated = true
	session.Stage = model.StageStartTransfer

	// Отправляем ответ (с новым именем, если файл был переименован)
	if renamed {
		h.responder.WriteSuccessWithRename(conn, finalName)
		log.Printf("[%s] File ready: %s (renamed from %s)", session.ClientAddr, finalName, req.FileName)
	} else {
		h.responder.WriteSuccess(conn, "")
		log.Printf("[%s] File ready: %s", session.ClientAddr, finalName)
	}

	return true
}

func (h *ConnectionHandler) handleStartTransfer(conn net.Conn, msg map[string]interface{}, session *model.Session) bool {
	if session.Stage != model.StageStartTransfer {
		log.Printf("[%s] Unexpected message, expected stage: %s", session.ClientAddr, session.Stage)
		h.responder.WriteError(conn, fmt.Sprintf("Expected message type for stage: %s", session.Stage))
		return false
	}

	var req model.StartTransferRequest
	data, _ := json.Marshal(msg)
	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("[%s] Invalid start_transfer request: %v", session.ClientAddr, err)
		h.responder.WriteError(conn, "Invalid start_transfer request")
		return false
	}

	session.TransferPort = req.Port

	// Извлекаем IP клиента
	clientIP := strings.Split(session.ClientAddr, ":")[0]

	log.Printf("[%s] Starting file transfer on port %d", session.ClientAddr, req.Port)

	// Получаем файл
	if err := h.transferService.ReceiveFile(clientIP, req.Port, session); err != nil {
		log.Printf("[%s] Transfer failed: %v", session.ClientAddr, err)
		h.responder.WriteError(conn, "Transfer failed")
		return false
	}

	session.Stage = model.StageEndTransfer
	return true
}

func (h *ConnectionHandler) handleEndTransfer(conn net.Conn, session *model.Session) bool {
	if session.Stage != model.StageEndTransfer {
		log.Printf("[%s] Unexpected message, expected stage: %s", session.ClientAddr, session.Stage)
		h.responder.WriteError(conn, fmt.Sprintf("Expected message type for stage: %s", session.Stage))
		return false
	}

	// Проверяем размер
	if session.ReceivedSize != session.ExpectedSize {
		log.Printf("[%s] Size mismatch: expected %d, got %d", session.ClientAddr, session.ExpectedSize, session.ReceivedSize)
		h.responder.WriteError(conn, fmt.Sprintf("Size mismatch: expected %d bytes, received %d bytes", session.ExpectedSize, session.ReceivedSize))
		return false
	}

	h.responder.WriteSuccess(conn, "File received successfully")
	return true
}

func (h *ConnectionHandler) cleanup(session *model.Session) {
	if session.FileCreated && session.ReceivedSize != session.ExpectedSize {
		log.Printf("[%s] Cleaning up incomplete file: %s", session.ClientAddr, session.FilePath)
		if err := h.fileService.DeleteFile(session.FilePath); err != nil {
			log.Printf("[%s] Failed to delete file: %v", session.ClientAddr, err)
		}
	}

	// Освобождаем имя файла
	if session.FilePath != "" {
		h.fileService.ReleaseFileName(session.FilePath)
	}
}
