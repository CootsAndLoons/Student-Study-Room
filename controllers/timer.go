package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type subscriber struct {
	user *models.User
	conn *websocket.Conn
}

type Hub struct {
	subscribers map[*subscriber]struct{}
	mu          sync.Mutex
	logf        func(f string, v ...any)
}

// Message types sent to clients
type MessageType string

const (
	MessageTypeUserJoined MessageType = "user_joined"
	MessageTypeUserLeft   MessageType = "user_left"
	MessageTypeUserList   MessageType = "user_list"
)

// WebSocketMessage is the wrapper for all messages sent to clients
type WebSocketMessage struct {
	Type MessageType `json:"type"`
	Data interface{} `json:"data"`
}

// UserInfo represents user data sent in messages
type UserInfo struct {
	UserID   uint   `json:"userId"`
	UserName string `json:"userName"`
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[*subscriber]struct{}),
		logf:        log.Printf,
	}
}

func (h *Hub) addSubscriber(s *subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[s] = struct{}{}
}

func (h *Hub) removeSubscriber(s *subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, s)
}

// getUserList returns a slice of all connected users
func (h *Hub) getUserList() []UserInfo {
	h.mu.Lock()
	defer h.mu.Unlock()

	users := make([]UserInfo, 0, len(h.subscribers))
	for sub := range h.subscribers {
		users = append(users, UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		})
	}
	return users
}

// sendToSubscriber sends a message to a specific subscriber
func (h *Hub) sendToSubscriber(s *subscriber, msg WebSocketMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return wsjson.Write(ctx, s.conn, msg)
}

// broadcast sends a message to all connected subscribers except the excluded one
func (h *Hub) broadcast(msg WebSocketMessage, exclude *subscriber) {
	h.mu.Lock()
	// Create a snapshot of subscribers to avoid holding lock during I/O
	subs := make([]*subscriber, 0, len(h.subscribers))
	for sub := range h.subscribers {
		if sub != exclude {
			subs = append(subs, sub)
		}
	}
	h.mu.Unlock()

	// Broadcast to all subscribers without holding the lock
	for _, sub := range subs {
		go func(s *subscriber) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := wsjson.Write(ctx, s.conn, msg); err != nil {
				h.logf("Error broadcasting to user %s: %v", s.user.Name, err)
			}
		}(sub)
	}
}

// Global hub instance to manage all study room connections
var globalHub = NewHub()

// SubscribeHandler handles websocket upgrade and connection lifecycle
func (hf *HandlerFactory) SubscribeHandler(w http.ResponseWriter, r *http.Request) {
	err := handleSubscription(w, r)

	// Handle different types of errors gracefully
	if errors.Is(err, context.Canceled) {
		return
	}
	if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
		websocket.CloseStatus(err) == websocket.StatusGoingAway {
		return
	}
	if err != nil {
		hf.Logger.Error("WebSocket error", err)
		return
	}
}

// handleSubscription manages the full lifecycle of a websocket connection
func handleSubscription(w http.ResponseWriter, r *http.Request) error {
	// Get user from context
	userCtx := customContext.GetUserContext(r.Context())

	// Upgrade HTTP connection to WebSocket
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return err
	}
	defer conn.CloseNow()

	// Create subscriber with user info and connection
	sub := &subscriber{
		user: userCtx,
		conn: conn,
	}

	// Add subscriber to hub
	globalHub.addSubscriber(sub)
	defer globalHub.removeSubscriber(sub)

	// Log connection
	courseName := r.PathValue("course")
	globalHub.logf("User %s (ID: %d) joined course: %s",
		sub.user.Name, sub.user.ID, courseName)

	// Send current user list to the new subscriber
	userList := globalHub.getUserList()
	msg := WebSocketMessage{
		Type: MessageTypeUserList,
		Data: userList,
	}
	if err := globalHub.sendToSubscriber(sub, msg); err != nil {
		globalHub.logf("Error sending user list: %v", err)
	}

	// Broadcast to all other users that someone joined
	joinMsg := WebSocketMessage{
		Type: MessageTypeUserJoined,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	globalHub.broadcast(joinMsg, sub)

	// Keep connection alive and wait for close
	ctx := conn.CloseRead(context.Background())
	<-ctx.Done()

	// Broadcast to all users that someone left
	leaveMsg := WebSocketMessage{
		Type: MessageTypeUserLeft,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	globalHub.broadcast(leaveMsg, nil)

	return ctx.Err()
}
