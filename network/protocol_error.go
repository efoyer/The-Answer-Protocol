package main

import (
	"fmt"
)

type ProtocolError struct {
	code int
	message string
}

// Exemple d'utilisation:
// return &ProtocolError{
// 			code: 201,
// 			message: "NAME_IN_USE",
// 		}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("ERR %03d %s", e.code, e.message)
}