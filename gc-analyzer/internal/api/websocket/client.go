package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// Client represents a WebSocket client connection
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	clientID string
	mu       sync.Mutex
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn) *Client {
	return &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		clientID: generateClientID(),
	}
}

// ClientID returns the client's unique identifier
func (c *Client) ClientID() string {
	return c.clientID
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		c.handleMessage(message)
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Batch queued messages
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage processes incoming WebSocket messages
func (c *Client) handleMessage(data []byte) {
	var msg ClientMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		c.SendError("invalid_message", "Invalid message format")
		return
	}

	switch msg.Type {
	case MessageTypeSubscribe:
		c.handleSubscribe(&msg)
	case MessageTypeUnsubscribe:
		c.handleUnsubscribe(&msg)
	case MessageTypeGetProgress:
		c.handleGetProgress(&msg)
	case MessageTypeCancelParse:
		c.handleCancelParse(&msg)
	default:
		c.SendError("unknown_message_type", "Unknown message type")
	}
}

// handleSubscribe handles subscription requests
func (c *Client) handleSubscribe(msg *ClientMessage) {
	if msg.FileID == "" {
		c.SendError("missing_file_id", "File ID is required for subscription")
		return
	}

	// Parse topics (default to all if not specified)
	topics := []string{"events", "stats", "progress", "diagnosis"}

	c.hub.subscribe <- &Subscription{
		ClientID: c.clientID,
		FileID:   mustParseObjectID(msg.FileID),
		Topics:   stringSliceToMap(topics),
	}

	// Send confirmation
	c.SendMessage(&Message{
		Type:      MessageTypeSubscribe,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]interface{}{"status": "subscribed", "file_id": msg.FileID, "topics": topics}),
	})
}

// handleUnsubscribe handles unsubscription requests
func (c *Client) handleUnsubscribe(msg *ClientMessage) {
	if msg.FileID == "" {
		c.SendError("missing_file_id", "File ID is required for unsubscription")
		return
	}

	c.hub.unsubscribe <- &Subscription{
		ClientID: c.clientID,
		FileID:   mustParseObjectID(msg.FileID),
	}

	// Send confirmation
	c.SendMessage(&Message{
		Type:      MessageTypeUnsubscribe,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]interface{}{"status": "unsubscribed", "file_id": msg.FileID}),
	})
}

// handleGetProgress handles progress query requests
func (c *Client) handleGetProgress(msg *ClientMessage) {
	if msg.FileID == "" {
		c.SendError("missing_file_id", "File ID is required")
		return
	}

	// This will be handled by the hub with access to parse service
	c.hub.getProgress <- &Subscription{
		ClientID: c.clientID,
		FileID:   mustParseObjectID(msg.FileID),
	}
}

// handleCancelParse handles parse cancellation requests
func (c *Client) handleCancelParse(msg *ClientMessage) {
	if msg.FileID == "" {
		c.SendError("missing_file_id", "File ID is required")
		return
	}

	c.hub.cancelParse <- &Subscription{
		ClientID: c.clientID,
		FileID:   mustParseObjectID(msg.FileID),
	}
}

// SendMessage sends a message to the client
func (c *Client) SendMessage(msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	select {
	case c.send <- data:
		return nil
	default:
		return ErrClientBufferFull
	}
}

// SendError sends an error message to the client
func (c *Client) SendError(code, message string) {
	msg := NewErrorMessage(code, message)
	_ = c.SendMessage(msg)
}

// Errors
var (
	ErrClientBufferFull = &ClientError{Message: "client buffer full"}
)

// ClientError represents a client error
type ClientError struct {
	Message string
}

func (e *ClientError) Error() string {
	return e.Message
}
