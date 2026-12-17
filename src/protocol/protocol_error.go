package protocol

import (
	"fmt"
	"strconv"
	"strings"
)

type ProtocolError struct {
	code    int
	message string
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("ERR %03d %s", e.code, e.message)
}

func GetError(line string) (*ProtocolError, error) {
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		return nil, ErrTooArguments
	}
	_, codeString, message := parts[0], parts[1], parts[2]
	code, err := strconv.Atoi(codeString)
	if err != nil {
		return nil, err
	}
	if message == "" {
		return nil, ErrInvalidArguments
	}
	return &ProtocolError{message: message, code: code}, nil
}

var (
	// Codes définis par la RFC TAP.
	ErrNameInUse          = &ProtocolError{code: 201, message: "NAME_IN_USE"}
	ErrNoExit             = &ProtocolError{code: 301, message: "NO_EXIT"}
	ErrNotInGroup         = &ProtocolError{code: 401, message: "NOT_IN_GROUP"}
	ErrAlreadyInGroup     = &ProtocolError{code: 402, message: "ALREADY_IN_GROUP"}
	ErrItemNotFound       = &ProtocolError{code: 404, message: "ITEM_NOT_FOUND"}
	ErrItemNotInInventory = &ProtocolError{code: 404, message: "ITEM_NOT_IN_INVENTORY"}
	ErrNPCNotFound        = &ProtocolError{code: 404, message: "NPC_NOT_FOUND"}
	ErrNPCNotHostile      = &ProtocolError{code: 405, message: "NPC_NOT_HOSTILE"}
	ErrNoQuestAvailable   = &ProtocolError{code: 406, message: "NO_QUEST_AVAILABLE"}
	ErrConnectionFailed   = &ProtocolError{code: 900, message: "CONNECTION_FAILED"}
	ErrSendFailed         = &ProtocolError{code: 901, message: "SEND_FAILED"}

	// Extensions du projet.
	ErrParsingError                = &ProtocolError{code: 302, message: "INVALID_CONFIG"}
	ErrInvalidCommand              = &ProtocolError{code: 400, message: "INVALID_COMMAND"}
	ErrNotAuthenticated            = &ProtocolError{code: 403, message: "NOT_AUTHENTICATED"}
	ErrLocationNotFound            = &ProtocolError{code: 407, message: "LOCATION_NOT_FOUND"}
	ErrUnknownCommand              = &ProtocolError{code: 410, message: "UNKNOWN_COMMAND"}
	ErrMessageTooLong              = &ProtocolError{code: 413, message: "MESSAGE_TOO_LONG"}
	ErrInvalidUTF8                 = &ProtocolError{code: 415, message: "INVALID_UTF8"}
	ErrInvalidScope                = &ProtocolError{code: 416, message: "INVALID_SCOPE"}
	ErrMessageMissing              = &ProtocolError{code: 417, message: "MESSAGE_MISSING"}
	ErrInvalidArguments            = &ProtocolError{code: 422, message: "INVALID_ARGUMENTS"}
	ErrControlCharactersNotAllowed = &ProtocolError{code: 423, message: "CONTROL_CHARACTERS_NOT_ALLOWED"}
	ErrEmptyValue                  = &ProtocolError{code: 424, message: "EMPTY_VALUE"}
	ErrTooArguments                = &ProtocolError{code: 425, message: "TOO_ARGUMENTS"}
	ErrPlayerNotFound              = &ProtocolError{code: 426, message: "PLAYER_NOT_FOUND"}
	ErrGroupNotFound               = &ProtocolError{code: 427, message: "GROUP_NOT_FOUND"}
	ErrNotInvited                  = &ProtocolError{code: 427, message: "NOT_INVITED"}
	ErrInternalError               = &ProtocolError{code: 500, message: "INTERNAL_ERROR"}
	ErrNotImplemented              = &ProtocolError{code: 501, message: "NOT_IMPLEMENTED"}
	ErrInvalidResponse             = &ProtocolError{code: 502, message: "INVALID_RESPONSE_SERVER"}
)
