package executer

import "errors"

var (
	ErrNoMoreStatements = errors.New("no more statements to execute")
	ErrUnknownStatement = errors.New("unknown statement type")
)
