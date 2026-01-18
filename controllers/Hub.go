package controllers

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/coder/websocket/wsjson"
	"github.com/jmoiron/sqlx"
)

type Hub struct {
	subscribers map[*subscriber]struct{}
	mu          sync.Mutex
	logf        func(f string, v ...any)
	db          *sqlx.DB
}

func NewHub(db *sqlx.DB) *Hub {
	return &Hub{
		subscribers: make(map[*subscriber]struct{}),
		logf:        log.Printf,
		db:          db,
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

func (h *Hub) sendToSubscriber(s *subscriber, msg WebSocketMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return wsjson.Write(ctx, s.conn, msg)
}

func (h *Hub) broadcast(msg WebSocketMessage, exclude *subscriber) {
	h.mu.Lock()
	subs := make([]*subscriber, 0, len(h.subscribers))
	for sub := range h.subscribers {
		if sub != exclude {
			subs = append(subs, sub)
		}
	}
	h.mu.Unlock()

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
