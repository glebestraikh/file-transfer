package model

import "time"

// Session представляет сессию передачи файла от клиента
type Session struct {
	ClientAddr   string
	FilePath     string
	ExpectedSize int64
	ReceivedSize int64
	Stage        Stage
	StartTime    time.Time
	FileCreated  bool
	TransferPort int
}
