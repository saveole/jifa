package websocket

import (
	"encoding/json"
	"time"

	"gc-analyzer/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MessageType represents the type of WebSocket message
type MessageType string

const (
	// Client -> Server messages
	MessageTypeSubscribe     MessageType = "subscribe"
	MessageTypeUnsubscribe   MessageType = "unsubscribe"
	MessageTypeGetProgress   MessageType = "get_progress"
	MessageTypeCancelParse   MessageType = "cancel_parse"

	// Server -> Client messages
	MessageTypeEvent         MessageType = "event"
	MessageTypeStats         MessageType = "stats"
	MessageTypeDiagnosis     MessageType = "diagnosis"
	MessageTypeProgress      MessageType = "progress"
	MessageTypeError         MessageType = "error"
	MessageTypeConnected     MessageType = "connected"
	MessageTypePong          MessageType = "pong"
)

// Message represents a WebSocket message
type Message struct {
	Type      MessageType     `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// ClientMessage represents messages from client
type ClientMessage struct {
	Type    MessageType `json:"type"`
	FileID  string      `json:"file_id,omitempty"`
	Request string      `json:"request,omitempty"`
}

// ConnectedPayload represents the connected message payload
type ConnectedPayload struct {
	ClientID string `json:"client_id"`
}

// EventPayload represents a new GC event notification
type EventPayload struct {
	FileID string      `json:"file_id"`
	Event  *model.GCEvent `json:"event"`
}

// StatsPayload represents a statistics update notification
type StatsPayload struct {
	FileID    string        `json:"file_id"`
	Stats     *model.GCModel `json:"stats"`
}

// DiagnosisPayload represents a diagnosis update notification
type DiagnosisPayload struct {
	FileID     string             `json:"file_id"`
	Diagnosis  *model.GCDiagnosis `json:"diagnosis"`
}

// ProgressPayload represents a parsing progress notification
type ProgressPayload struct {
	FileID  string `json:"file_id"`
	Status  string `json:"status"`
	Percentage int  `json:"percentage"`
	EventsParsed int32 `json:"events_parsed"`
	ElapsedSeconds float64 `json:"elapsed_seconds"`
	EstimatedRemaining float64 `json:"estimated_remaining_seconds"`
	Error string `json:"error,omitempty"`
}

// ErrorPayload represents an error message
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SubscribePayload represents subscription details
type SubscribePayload struct {
	FileID string `json:"file_id"`
	Topics []string `json:"topics"` // "events", "stats", "progress"
}

// Subscription represents a client subscription
type Subscription struct {
	ClientID string
	FileID   primitive.ObjectID
	Topics   map[string]bool
}

// NewMessage creates a new WebSocket message
func NewMessage(msgType MessageType, payload interface{}) (*Message, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:      msgType,
		Timestamp: time.Now(),
		Payload:   payloadBytes,
	}, nil
}

// NewErrorMessage creates an error message
func NewErrorMessage(code, message string) *Message {
	return &Message{
		Type:      MessageTypeError,
		Timestamp: time.Now(),
		Payload:   mustMarshal(ErrorPayload{Code: code, Message: message}),
	}
}

func mustMarshal(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
