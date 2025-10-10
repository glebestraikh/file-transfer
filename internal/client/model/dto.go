package model

// FileInfoRequest отправляет информацию о файле серверу
type FileInfoRequest struct {
	Type     string `json:"type"`
	FileName string `json:"fileName"`
	FileSize int64  `json:"fileSize"`
}

// StartTransferRequest уведомляет сервер о готовности к передаче
type StartTransferRequest struct {
	Type string `json:"type"`
	Port int    `json:"port"`
}

// EndTransferRequest завершает сессию передачи
type EndTransferRequest struct {
	Type string `json:"type"`
}

// Response ответ от сервера
type Response struct {
	Type     string `json:"type"`
	Message  string `json:"message,omitempty"`
	FileName string `json:"fileName,omitempty"`
}
