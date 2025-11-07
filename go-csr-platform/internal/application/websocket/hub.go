package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Inbound messages from the clients
	broadcast chan []byte

	// Room-based messaging
	rooms map[string]map[*Client]bool

	// Mutex for thread safety
	mutex sync.RWMutex
}

// Client represents a websocket client
type Client struct {
	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// Client metadata
	userID   uuid.UUID
	userName string
	roles    []string
	rooms    []string

	// Hub reference
	hub *Hub
}

// Message represents a websocket message
type Message struct {
	Type      string                 `json:"type"`
	Event     string                 `json:"event"`
	Data      interface{}            `json:"data"`
	Room      string                 `json:"room,omitempty"`
	UserID    uuid.UUID              `json:"user_id,omitempty"`
	Timestamp int64                  `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// Event types
const (
	EventCampaignCreated   = "campaign.created"
	EventCampaignUpdated   = "campaign.updated"
	EventCampaignApproved  = "campaign.approved"
	EventCampaignRejected  = "campaign.rejected"
	EventDonationCreated   = "donation.created"
	EventDonationCompleted = "donation.completed"
	EventUserJoined        = "user.joined"
	EventUserLeft          = "user.left"
	EventNotification      = "notification"
	EventSystemAlert       = "system.alert"
	EventHeartbeat         = "heartbeat"
)

// Room types
const (
	RoomGlobal     = "global"
	RoomAdmin      = "admin"
	RoomCampaign   = "campaign:"
	RoomUser       = "user:"
	RoomDepartment = "department:"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin in development
		// In production, implement proper origin checking
		return true
	},
}

// NewHub creates a new websocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		rooms:      make(map[string]map[*Client]bool),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// ServeWS handles websocket requests from clients
func (h *Hub) ServeWS(c *gin.Context) {
	// Get user information from JWT token (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userName, _ := c.Get("user_name")
	userRole, _ := c.Get("user_role")

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	// Create client
	client := &Client{
		conn:     conn,
		send:     make(chan []byte, 256),
		userID:   userID.(uuid.UUID),
		userName: userName.(string),
		roles:    []string{userRole.(string)},
		hub:      h,
	}

	// Register client
	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.clients[client] = true

	// Add client to default rooms
	h.addClientToRoom(client, RoomGlobal)
	h.addClientToRoom(client, RoomUser+client.userID.String())

	// Add to admin room if user is admin
	for _, role := range client.roles {
		if role == "admin" || role == "super_admin" {
			h.addClientToRoom(client, RoomAdmin)
			break
		}
	}

	log.Printf("Client %s (%s) connected", client.userName, client.userID.String())

	// Send welcome message
	welcomeMsg := Message{
		Type:      "system",
		Event:     "connected",
		Data:      map[string]interface{}{"message": "Connected to ACME CSR Platform"},
		Timestamp: getCurrentTimestamp(),
	}

	if data, err := json.Marshal(welcomeMsg); err == nil {
		select {
		case client.send <- data:
		default:
			h.unregisterClient(client)
		}
	}

	// Notify others in global room
	h.BroadcastToRoom(RoomGlobal, Message{
		Type:      "user",
		Event:     EventUserJoined,
		Data:      map[string]interface{}{"user_name": client.userName},
		UserID:    client.userID,
		Timestamp: getCurrentTimestamp(),
	}, client.userID)
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)

		// Remove from all rooms
		for roomName, room := range h.rooms {
			delete(room, client)
			if len(room) == 0 {
				delete(h.rooms, roomName)
			}
		}

		log.Printf("Client %s (%s) disconnected", client.userName, client.userID.String())

		// Notify others in global room
		h.BroadcastToRoom(RoomGlobal, Message{
			Type:      "user",
			Event:     EventUserLeft,
			Data:      map[string]interface{}{"user_name": client.userName},
			UserID:    client.userID,
			Timestamp: getCurrentTimestamp(),
		}, client.userID)
	}
}

// broadcastMessage broadcasts a message to all clients
func (h *Hub) broadcastMessage(message []byte) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			delete(h.clients, client)
			close(client.send)
		}
	}
}

// BroadcastToAll broadcasts a message to all connected clients
func (h *Hub) BroadcastToAll(message Message) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastToRoom broadcasts a message to all clients in a specific room
func (h *Hub) BroadcastToRoom(roomName string, message Message, excludeUserID ...uuid.UUID) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	room, exists := h.rooms[roomName]
	if !exists {
		return
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling room message: %v", err)
		return
	}

	// Create map for excluded users
	excluded := make(map[uuid.UUID]bool)
	for _, id := range excludeUserID {
		excluded[id] = true
	}

	for client := range room {
		// Skip excluded users
		if excluded[client.userID] {
			continue
		}

		select {
		case client.send <- data:
		default:
			delete(h.clients, client)
			delete(room, client)
			close(client.send)
		}
	}
}

// BroadcastToUser sends a message to a specific user
func (h *Hub) BroadcastToUser(userID uuid.UUID, message Message) {
	roomName := RoomUser + userID.String()
	h.BroadcastToRoom(roomName, message)
}

// BroadcastToAdmins sends a message to all admin users
func (h *Hub) BroadcastToAdmins(message Message) {
	h.BroadcastToRoom(RoomAdmin, message)
}

// JoinCampaignRoom adds a client to a campaign-specific room
func (h *Hub) JoinCampaignRoom(userID uuid.UUID, campaignID uuid.UUID) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	client := h.findClientByUserID(userID)
	if client != nil {
		roomName := RoomCampaign + campaignID.String()
		h.addClientToRoom(client, roomName)
	}
}

// LeaveCampaignRoom removes a client from a campaign-specific room
func (h *Hub) LeaveCampaignRoom(userID uuid.UUID, campaignID uuid.UUID) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	client := h.findClientByUserID(userID)
	if client != nil {
		roomName := RoomCampaign + campaignID.String()
		h.removeClientFromRoom(client, roomName)
	}
}

// BroadcastCampaignUpdate sends campaign updates to relevant users
func (h *Hub) BroadcastCampaignUpdate(campaignID uuid.UUID, event string, data interface{}) {
	message := Message{
		Type:      "campaign",
		Event:     event,
		Data:      data,
		Timestamp: getCurrentTimestamp(),
		Metadata: map[string]interface{}{
			"campaign_id": campaignID.String(),
		},
	}

	// Broadcast to global room for general updates
	h.BroadcastToRoom(RoomGlobal, message)

	// Broadcast to campaign-specific room
	campaignRoom := RoomCampaign + campaignID.String()
	h.BroadcastToRoom(campaignRoom, message)
}

// BroadcastDonationUpdate sends donation updates
func (h *Hub) BroadcastDonationUpdate(campaignID uuid.UUID, donationData interface{}) {
	message := Message{
		Type:      "donation",
		Event:     EventDonationCreated,
		Data:      donationData,
		Timestamp: getCurrentTimestamp(),
		Metadata: map[string]interface{}{
			"campaign_id": campaignID.String(),
		},
	}

	// Broadcast to global room
	h.BroadcastToRoom(RoomGlobal, message)

	// Broadcast to campaign-specific room
	campaignRoom := RoomCampaign + campaignID.String()
	h.BroadcastToRoom(campaignRoom, message)
}

// SendNotification sends a notification to a specific user
func (h *Hub) SendNotification(userID uuid.UUID, title, message string, notificationType string) {
	notification := Message{
		Type:  "notification",
		Event: EventNotification,
		Data: map[string]interface{}{
			"title":   title,
			"message": message,
			"type":    notificationType,
		},
		UserID:    userID,
		Timestamp: getCurrentTimestamp(),
	}

	h.BroadcastToUser(userID, notification)
}

// GetConnectedUsers returns a list of connected users
func (h *Hub) GetConnectedUsers() []map[string]interface{} {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	var users []map[string]interface{}
	for client := range h.clients {
		users = append(users, map[string]interface{}{
			"user_id":   client.userID.String(),
			"user_name": client.userName,
			"roles":     client.roles,
		})
	}

	return users
}

// GetRoomStats returns statistics about rooms
func (h *Hub) GetRoomStats() map[string]int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	stats := make(map[string]int)
	for roomName, room := range h.rooms {
		stats[roomName] = len(room)
	}

	return stats
}

// Helper methods
func (h *Hub) addClientToRoom(client *Client, roomName string) {
	if h.rooms[roomName] == nil {
		h.rooms[roomName] = make(map[*Client]bool)
	}
	h.rooms[roomName][client] = true
	client.rooms = append(client.rooms, roomName)
}

func (h *Hub) removeClientFromRoom(client *Client, roomName string) {
	if room, exists := h.rooms[roomName]; exists {
		delete(room, client)
		if len(room) == 0 {
			delete(h.rooms, roomName)
		}
	}

	// Remove from client's room list
	for i, room := range client.rooms {
		if room == roomName {
			client.rooms = append(client.rooms[:i], client.rooms[i+1:]...)
			break
		}
	}
}

func (h *Hub) findClientByUserID(userID uuid.UUID) *Client {
	for client := range h.clients {
		if client.userID == userID {
			return client
		}
	}
	return nil
}

func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}
