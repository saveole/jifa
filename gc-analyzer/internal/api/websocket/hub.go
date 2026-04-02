package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/service"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// upgrader is the WebSocket upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// GetUpgrader returns the WebSocket upgrader
func GetUpgrader() *websocket.Upgrader {
	return &upgrader
}

// Hub maintains the set of active WebSocket clients and broadcasts messages
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Client subscriptions: clientID -> subscriptions
	subscriptions map[string]map[primitive.ObjectID]map[string]bool // clientID -> fileID -> topics

	// Inbound messages from clients
	broadcast chan []byte

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Subscribe requests
	subscribe chan *Subscription

	// Unsubscribe requests
	unsubscribe chan *Subscription

	// Get progress requests
	getProgress chan *Subscription

	// Cancel parse requests
	cancelParse chan *Subscription

	// Services
	fileService  *service.FileService
	parseService *service.ParseService

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

// NewHub creates a new Hub instance
func NewHub(fileService *service.FileService, parseService *service.ParseService) *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		subscriptions: make(map[string]map[primitive.ObjectID]map[string]bool),
		broadcast:     make(chan []byte, 256),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		subscribe:     make(chan *Subscription, 64),
		unsubscribe:   make(chan *Subscription, 64),
		getProgress:   make(chan *Subscription, 64),
		cancelParse:   make(chan *Subscription, 64),
		fileService:   fileService,
		parseService:  parseService,
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)

		case sub := <-h.subscribe:
			h.handleSubscribe(sub)

		case sub := <-h.unsubscribe:
			h.handleUnsubscribe(sub)

		case sub := <-h.getProgress:
			h.handleGetProgress(sub)

		case sub := <-h.cancelParse:
			h.handleCancelParse(sub)
		}
	}
}

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	h.clients[client] = true
	h.subscriptions[client.ClientID()] = make(map[primitive.ObjectID]map[string]bool)
	h.mu.Unlock()

	// Send connected message
	msg, _ := NewMessage(MessageTypeConnected, ConnectedPayload{ClientID: client.ClientID()})
	_ = client.SendMessage(msg)

	log.Printf("WebSocket client connected: %s", client.ClientID())
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		delete(h.subscriptions, client.ClientID())
		close(client.send)
	}
	h.mu.Unlock()

	log.Printf("WebSocket client disconnected: %s", client.ClientID())
}

// broadcastMessage broadcasts a message to all clients
func (h *Hub) broadcastMessage(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			// Client buffer full, skip
		}
	}
}

// handleSubscribe handles a subscription request
func (h *Hub) handleSubscribe(sub *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.subscriptions[sub.ClientID]; ok {
		subs[sub.FileID] = sub.Topics
	}
}

// handleUnsubscribe handles an unsubscription request
func (h *Hub) handleUnsubscribe(sub *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.subscriptions[sub.ClientID]; ok {
		delete(subs, sub.FileID)
	}
}

// handleGetProgress handles a progress query request
func (h *Hub) handleGetProgress(sub *Subscription) {
	h.mu.RLock()
	client := h.findClientByID(sub.ClientID)
	h.mu.RUnlock()

	if client == nil {
		return
	}

	progress := h.parseService.GetProgress(sub.FileID)
	if progress == nil {
		client.SendError("no_progress", "No parsing in progress for this file")
		return
	}

	msg, _ := NewMessage(MessageTypeProgress, ProgressPayload{
		FileID:           progress.FileID.Hex(),
		Status:           string(progress.Status),
		Percentage:       progress.Percentage,
		EventsParsed:     progress.EventsParsed,
		ElapsedSeconds:   progress.ElapsedSeconds,
		EstimatedRemaining: progress.EstimatedRemaining,
	})
	_ = client.SendMessage(msg)
}

// handleCancelParse handles a parse cancellation request
func (h *Hub) handleCancelParse(sub *Subscription) {
	h.mu.RLock()
	client := h.findClientByID(sub.ClientID)
	h.mu.RUnlock()

	if client == nil {
		return
	}

	err := h.parseService.CancelParse(sub.FileID)
	if err != nil {
		client.SendError("cancel_failed", err.Error())
		return
	}

	msg, _ := NewMessage(MessageTypeProgress, ProgressPayload{
		FileID:   sub.FileID.Hex(),
		Status:   "cancelled",
	})
	_ = client.SendMessage(msg)
}

// findClientByID finds a client by ID
func (h *Hub) findClientByID(clientID string) *Client {
	for client := range h.clients {
		if client.ClientID() == clientID {
			return client
		}
	}
	return nil
}

// BroadcastEvent broadcasts a new GC event to subscribed clients
func (h *Hub) BroadcastEvent(fileID primitive.ObjectID, event *model.GCEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg, _ := NewMessage(MessageTypeEvent, EventPayload{
		FileID: fileID.Hex(),
		Event:  event,
	})
	data, _ := json.Marshal(msg)

	for clientID, subs := range h.subscriptions {
		if topics, ok := subs[fileID]; ok && topics["events"] {
			if client := h.findClientByID(clientID); client != nil {
				select {
				case client.send <- data:
				default:
				}
			}
		}
	}
}

// BroadcastStats broadcasts statistics update to subscribed clients
func (h *Hub) BroadcastStats(fileID primitive.ObjectID, stats *model.GCModel) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg, _ := NewMessage(MessageTypeStats, StatsPayload{
		FileID: fileID.Hex(),
		Stats:  stats,
	})
	data, _ := json.Marshal(msg)

	for clientID, subs := range h.subscriptions {
		if topics, ok := subs[fileID]; ok && topics["stats"] {
			if client := h.findClientByID(clientID); client != nil {
				select {
				case client.send <- data:
				default:
				}
			}
		}
	}
}

// BroadcastDiagnosis broadcasts diagnosis update to subscribed clients
func (h *Hub) BroadcastDiagnosis(fileID primitive.ObjectID, diagnosis *model.GCDiagnosis) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg, _ := NewMessage(MessageTypeDiagnosis, DiagnosisPayload{
		FileID:    fileID.Hex(),
		Diagnosis: diagnosis,
	})
	data, _ := json.Marshal(msg)

	for clientID, subs := range h.subscriptions {
		if topics, ok := subs[fileID]; ok && topics["diagnosis"] {
			if client := h.findClientByID(clientID); client != nil {
				select {
				case client.send <- data:
				default:
				}
			}
		}
	}
}

// BroadcastProgress broadcasts parse progress to subscribed clients
func (h *Hub) BroadcastProgress(fileID primitive.ObjectID, progress *service.ParseProgress) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg, _ := NewMessage(MessageTypeProgress, ProgressPayload{
		FileID:             fileID.Hex(),
		Status:             string(progress.Status),
		Percentage:         progress.Percentage,
		EventsParsed:       progress.EventsParsed,
		ElapsedSeconds:     progress.ElapsedSeconds,
		EstimatedRemaining: progress.EstimatedRemaining,
	})
	data, _ := json.Marshal(msg)

	for clientID, subs := range h.subscriptions {
		if topics, ok := subs[fileID]; ok && topics["progress"] {
			if client := h.findClientByID(clientID); client != nil {
				select {
				case client.send <- data:
				default:
				}
			}
		}
	}
}

// RegisterClient registers a new client (public method)
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client (public method)
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}

// GetFileService returns the file service
func (h *Hub) GetFileService() *service.FileService {
	return h.fileService
}

// GetParseService returns the parse service
func (h *Hub) GetParseService() *service.ParseService {
	return h.parseService
}

// Helper functions

// generateClientID generates a unique client ID
func generateClientID() string {
	return primitive.NewObjectID().Hex()
}

// mustParseObjectID parses an ObjectID string or panics
func mustParseObjectID(id string) primitive.ObjectID {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return primitive.NilObjectID
	}
	return oid
}

// stringSliceToMap converts a string slice to a map with true values
func stringSliceToMap(slice []string) map[string]bool {
	result := make(map[string]bool)
	for _, s := range slice {
		result[s] = true
	}
	return result
}
