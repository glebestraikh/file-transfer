package model

// Stage описывает текущий этап протокола
type Stage = string

const (
	StageFileInfo      Stage = "file_info"
	StageStartTransfer Stage = "start_transfer"
	StageEndTransfer   Stage = "end_transfer"
)
