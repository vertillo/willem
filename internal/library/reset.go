package library

import "errors"

const (
	ResetIdle          = "idle"
	ResetCleaning      = "cleaning"
	ResetCleanupFailed = "cleanup_failed"
	ResetComplete      = "complete"
)

var ErrResetBusy = errors.New("an operation prevents resetting Willem")

type ResetState struct {
	Generation int64  `json:"generation"`
	Phase      string `json:"phase"`
	ScanJobID  string `json:"scanJobId"`
}

func (s ResetState) Pending() bool {
	return s.Phase == ResetCleaning || s.Phase == ResetCleanupFailed
}

type ResetBusyError struct{ Operation string }

func (e ResetBusyError) Error() string { return ErrResetBusy.Error() + ": " + e.Operation }
func (e ResetBusyError) Unwrap() error { return ErrResetBusy }
