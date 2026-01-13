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
	// we will add extra functionality for the timer
}

type timerServer struct {
	serveMux      http.ServeMux
	logf          func(f string, v ...any)
	subscribersMu sync.Mutex
	subscribers   map[*subscriber]struct{}
}

// Message types sent to clients
type MessageType string

const (
	MessageTypeUserJoined MessageType = "user_joined"
	MessageTypeUserLeft   MessageType = "user_left"
	MessageTypeUserList   MessageType = "user_list"
)

type WebSocketMessage struct {
	Type MessageType `json:"type"`
	Data interface{} `json:"data"`
}

type UserInfo struct {
	UserID   uint   `json:"userId"`
	UserName string `json:"userName"`
}

func NewTimerServer() *timerServer {
	cs := &timerServer{
		logf:        log.Printf,
		subscribers: make(map[*subscriber]struct{}),
	}
	cs.serveMux.Handle("/", http.FileServer(http.Dir(".")))
	cs.serveMux.HandleFunc("/subscribe", cs.SubscribeHandler)

	return cs
}

func (cs *timerServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cs.serveMux.ServeHTTP(w, r)
}

func (cs *timerServer) SubscribeHandler(w http.ResponseWriter, r *http.Request) {
	err := cs.subscribe(w, r)
	if errors.Is(err, context.Canceled) {
		return
	}
	if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
		websocket.CloseStatus(err) == websocket.StatusGoingAway {
		return
	}
	if err != nil {
		cs.logf("%v", err)
		return
	}
}

func (cs *timerServer) subscribe(w http.ResponseWriter, r *http.Request) error {
	userCtx := customContext.GetUserContext(r.Context())

	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return err
	}
	defer c.CloseNow()

	subscriber := &subscriber{
		user: userCtx,
		conn: c,
	}

	cs.addSubscriber(subscriber)
	defer cs.deleteSubscriber(subscriber)

	courseName := r.PathValue("course")
	cs.logf("WebSocket connected: User %s (ID: %d) joined course: %s",
		subscriber.user.Name, subscriber.user.ID, courseName)

	// Send current user list to the new subscriber
	cs.sendUserList(subscriber)

	// Broadcast to all other users that someone joined
	cs.broadcastUserJoined(subscriber)

	// Keep connection alive and wait for close
	ctx := c.CloseRead(context.Background())
	<-ctx.Done()

	// Broadcast to all users that someone left
	cs.broadcastUserLeft(subscriber)

	return ctx.Err()
}

func (cs *timerServer) addSubscriber(s *subscriber) {
	cs.subscribersMu.Lock()
	cs.subscribers[s] = struct{}{}
	cs.subscribersMu.Unlock()
}

func (cs *timerServer) deleteSubscriber(s *subscriber) {
	cs.subscribersMu.Lock()
	delete(cs.subscribers, s)
	cs.subscribersMu.Unlock()
}

// sendUserList sends the complete list of connected users to a specific subscriber
func (cs *timerServer) sendUserList(target *subscriber) {
	cs.subscribersMu.Lock()
	users := make([]UserInfo, 0, len(cs.subscribers))
	for sub := range cs.subscribers {
		users = append(users, UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		})
	}
	cs.subscribersMu.Unlock()

	msg := WebSocketMessage{
		Type: MessageTypeUserList,
		Data: users,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := wsjson.Write(ctx, target.conn, msg); err != nil {
		cs.logf("Error sending user list: %v", err)
	}
}

// broadcastUserJoined notifies all subscribers (except the new one) that a user joined
func (cs *timerServer) broadcastUserJoined(newSub *subscriber) {
	userInfo := UserInfo{
		UserID:   uint(newSub.user.ID),
		UserName: newSub.user.Name,
	}

	msg := WebSocketMessage{
		Type: MessageTypeUserJoined,
		Data: userInfo,
	}

	cs.broadcast(msg, newSub)
}

// broadcastUserLeft notifies all subscribers that a user left
func (cs *timerServer) broadcastUserLeft(leftSub *subscriber) {
	userInfo := UserInfo{
		UserID:   uint(leftSub.user.ID),
		UserName: leftSub.user.Name,
	}

	msg := WebSocketMessage{
		Type: MessageTypeUserLeft,
		Data: userInfo,
	}

	cs.broadcast(msg, nil)
}

// broadcast sends a message to all subscribers except the excluded one
func (cs *timerServer) broadcast(msg WebSocketMessage, exclude *subscriber) {
	cs.subscribersMu.Lock()
	// Create a snapshot of subscribers to avoid holding lock during I/O
	subs := make([]*subscriber, 0, len(cs.subscribers))
	for sub := range cs.subscribers {
		if sub != exclude {
			subs = append(subs, sub)
		}
	}
	cs.subscribersMu.Unlock()

	// Now broadcast without holding the lock
	for _, sub := range subs {
		go func(s *subscriber) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := wsjson.Write(ctx, s.conn, msg); err != nil {
				if err.Error() != "use of closed network connection" {
					cs.logf("Error broadcasting to user %s: %v", s.user.Name, err)
				}
			}
		}(sub)
	}
}
