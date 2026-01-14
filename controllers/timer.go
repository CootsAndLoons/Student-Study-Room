package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jmoiron/sqlx"
)

type subscriber struct {
	user *models.User
	conn *websocket.Conn
}

type Hub struct {
	subscribers map[*subscriber]struct{}
	mu          sync.Mutex
	logf        func(f string, v ...any)
	db          *sqlx.DB
}

// Message types sent to clients
type MessageType string

const (
	MessageTypeUserJoined  MessageType = "user_joined"
	MessageTypeUserLeft    MessageType = "user_left"
	MessageTypeUserList    MessageType = "user_list"
	MessageTypeTimerUpdate MessageType = "timer_update"
	MessageTypeStartTimer  MessageType = "start_timer"
	MessageTypeStopTimer   MessageType = "stop_timer"
	MessageTypeDailyStats  MessageType = "daily_stats"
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
	IsActive bool   `json:"isActive"`
}

// TimerUpdate represents a timer update from a client
type TimerUpdate struct {
	UserID  uint `json:"userId"`
	Seconds int  `json:"seconds"`
}

type DailyStatsUpdate struct {
	UserID         uint   `json:"userId"`
	TotalTime      string `json:"totalTime"`      // HH:MM:SS
	LongestStreak  string `json:"longestStreak"`  // HH:MM:SS
	FirstStartTime string `json:"firstStartTime"` // HH:MM
	LastEndTime    string `json:"lastEndTime"`    // HH:MM
	IsActive       bool   `json:"isActive"`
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

// getUserList returns a slice of all connected users
func (h *Hub) getUserList() []UserInfo {
	h.mu.Lock()
	defer h.mu.Unlock()

	users := make([]UserInfo, 0, len(h.subscribers))
	for sub := range h.subscribers {
		users = append(users, UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
			IsActive: false, // Default to false, logic below will need to check actual status if we tracked it in hub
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

// Global hub instance to manage all study room connections - initialized in main or via setter
var globalHub *Hub

// InitGlobalHub initializes the global hub with DB connection
func InitGlobalHub(db *sqlx.DB) {
	globalHub = NewHub(db)
}

// SubscribeHandler handles websocket upgrade and connection lifecycle
func (hf *HandlerFactory) SubscribeHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure global hub is initialized (idempotent-ish or check nil)
	if globalHub == nil {
		InitGlobalHub(hf.DB)
	}
	err := handleSubscription(hf, w, r)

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
func handleSubscription(hf *HandlerFactory, w http.ResponseWriter, r *http.Request) error {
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
	globalHub.addSubscriber(sub)
	defer func() {
		globalHub.removeSubscriber(sub)
		// Auto-pause on disconnect/back button
		// We use hardcoded subjectID=1
		if err := models.EndSession(hf.DB, sub.user.ID, 1); err != nil {
			globalHub.logf("Error auto-pausing (EndSession) for user %s: %v", sub.user.Name, err)
		}
		globalHub.logf("User %s disconnected - Auto-pausing", sub.user.Name)
	}()

	// Log connection
	courseName := r.PathValue("course")
	// TODO: Get SubjectID from courseName/DB. For now assuming subjectID mapping exists or passed differently.
	// In strict architecture, we need to look up SubjectID from CourseName to log sessions correctly.
	// For this implementation, I will skip the lookup to keep it simple as requested, but ideally we need it.
	// Let's defer that and focus on Timer Logic. Models require SubjectID.

	globalHub.logf("User %s (ID: %d) joined course: %s",
		sub.user.Name, sub.user.ID, courseName)

	// Fetch today's stats from DB to initialize timer
	// Temporary hardcoded subjectID = 1. Ideally lookup from courseName/Map.
	stats, isActive, activeSession, err := models.GetTodayStats(hf.DB, sub.user.ID, 1)
	if err != nil {
		globalHub.logf("Error fetching stats for user %s: %v", sub.user.Name, err)
	}

	currentTimerSeconds := 0
	if stats != nil {
		currentTimerSeconds = stats.TotalTimeSeconds
	}

	// If active, add elapsed time since start
	if isActive && activeSession != nil {
		startTime, _ := time.Parse(time.RFC3339, activeSession.StartTime)
		elapsed := int(time.Since(startTime).Seconds())
		currentTimerSeconds += elapsed
	}

	// Send current user list to the new subscriber
	userList := globalHub.getUserList()
	// Update active status in user list for this user?
	// The current logic doesn't store state in hub, so we rely on client msg?
	// But we just calculated it. Let's send a special initial "sync" message or just timer update.

	msg := WebSocketMessage{
		Type: MessageTypeUserList,
		Data: userList,
	}
	if err := globalHub.sendToSubscriber(sub, msg); err != nil {
		globalHub.logf("Error sending user list: %v", err)
	}

	// Send initial timer state to the user so they resume correctly
	initTimerMsg := WebSocketMessage{
		Type: MessageTypeTimerUpdate,
		Data: TimerUpdate{
			UserID:  uint(sub.user.ID),
			Seconds: currentTimerSeconds,
		},
	}
	globalHub.sendToSubscriber(sub, initTimerMsg)

	// Send initial daily stats
	if stats != nil {
		firstStart := "--:--"
		if stats.FirstStartTime != nil {
			firstStart = *stats.FirstStartTime
		}
		lastEnd := "--:--"
		if stats.LastEndTime != nil {
			lastEnd = *stats.LastEndTime
		}

		// Format seconds to HH:MM:SS
		totalDur := time.Duration(currentTimerSeconds) * time.Second
		streakDur := time.Duration(stats.LongestStreakSeconds) * time.Second

		// Helper to format duration
		fmtDuration := func(d time.Duration) string {
			h := int(d.Hours())
			m := int(d.Minutes()) % 60
			s := int(d.Seconds()) % 60
			return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
		}

		statsMsg := WebSocketMessage{
			Type: MessageTypeDailyStats,
			Data: DailyStatsUpdate{
				UserID:         uint(sub.user.ID),
				TotalTime:      fmtDuration(totalDur),
				LongestStreak:  fmtDuration(streakDur),
				FirstStartTime: firstStart,
				LastEndTime:    lastEnd,
				IsActive:       isActive,
			},
		}
		globalHub.sendToSubscriber(sub, statsMsg)
	}

	// If active, we should probably tell them "start" or client infers from non-zero?
	// Client starts timer automatically on load. If we send a high value, it catches up?
	// But `isActive` tells if it should be ticking or paused.
	// We might need a `TimerSync` message with state: Paused/Running.
	// For now, let's stick to the prompt: user presses to begin session.
	// If they refresh page and session is active, client should auto-resume. I'll handle that on client.

	// Broadcast to all other users that someone joined
	joinMsg := WebSocketMessage{
		Type: MessageTypeUserJoined,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	globalHub.broadcast(joinMsg, sub)
	globalHub.logf("[DEBUG] Broadcasted user_joined for %s", sub.user.Name)

	// Read messages from this client in a loop
	for {
		// Read the next message
		_, data, err := conn.Read(r.Context())
		if err != nil {
			// Connection closed or error occurred
			globalHub.logf("User %s disconnected: %v", sub.user.Name, err)
			break
		}

		// Log raw message receive
		// globalHub.logf("[DEBUG] Received message from %s: %s", sub.user.Name, string(data))

		// Handle different message types
		// We expect a structure that wraps the type and data.
		// Existing implementation reads into a generic struct or specific based on logic?
		// The previous code read purely `TimerUpdate`. We need to handle `start` and `stop`.
		// Let's unmarshal into a map or generic struct first to check type.

		var rawMsg map[string]interface{}
		if err := json.Unmarshal(data, &rawMsg); err != nil {
			globalHub.logf("[ERROR] Failed to unmarshal message from %s: %v", sub.user.Name, err)
			continue
		}

		msgType, ok := rawMsg["type"].(string)
		if !ok {
			// If no type, assume generic timer update from previous implementation?
			// Or better, let's enforce type "timer_update" from client.
			// Previous client code sent: { userId: ..., seconds: ... } without type wrapper for the update itself?
			// Actually `ws.send(JSON.stringify(update))` where update = {userId, seconds}.
			// So it treats it as TimerUpdate directly.

			// BACKWARD COMPATIBILITY / HYBRID APPROACH:
			// If we can unmarshal as TimerUpdate, treat as update.
			var timerUpdate TimerUpdate
			if err := json.Unmarshal(data, &timerUpdate); err == nil && timerUpdate.UserID != 0 {
				// Broadcast timer update
				updateMsg := WebSocketMessage{
					Type: MessageTypeTimerUpdate,
					Data: timerUpdate,
				}
				globalHub.broadcast(updateMsg, nil)
				continue
			}
			globalHub.logf("[WARN] Message from %s has no type and is not TimerUpdate", sub.user.Name)
		}

		globalHub.logf("[DEBUG] Processing message type '%s' from %s", msgType, sub.user.Name)

		// Handle explicit types
		switch MessageType(msgType) {
		case MessageTypeStartTimer:
			// 1. Call DB Start
			// We use hardcoded subjectID=1 for now as per plan
			_, err := models.StartSession(hf.DB, sub.user.ID, 1)
			if err != nil {
				globalHub.logf("Error starting session for user %s: %v", sub.user.Name, err)
				// If error (e.g. already active), we should still probably ack success or ignore
			}
			globalHub.logf("User %s STARTED timer", sub.user.Name)

			// Re-fetch and broadcast stats to update "Start Time" and "Active" status
			newStats, newIsActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, 1)
			if newStats != nil {
				// Broadcast stats update for this user (at least to themselves, but others might want "Active" status)
				// For now, send to self to update UI
				// COPY-PASTE helpers from above or refactor. Inline for now.
				fmtDuration := func(d time.Duration) string {
					h := int(d.Hours())
					m := int(d.Minutes()) % 60
					s := int(d.Seconds()) % 60
					return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
				}

				// Active session time is included in Total in GetTodayStats?
				// No, GetTodayStats returns stored stats. Current active duration needs to be added for "Current Total".
				// But "Total Today" in DB is usually "Completed Sessions".
				// YPT usually shows "Total + Current".
				// For simplicity, let's trigger a stats update.

				firstStart := "--:--"
				if newStats.FirstStartTime != nil {
					firstStart = *newStats.FirstStartTime
				}
				lastEnd := "--:--"
				if newStats.LastEndTime != nil {
					lastEnd = *newStats.LastEndTime
				}

				statsMsg := WebSocketMessage{
					Type: MessageTypeDailyStats,
					Data: DailyStatsUpdate{
						UserID:         uint(sub.user.ID),
						TotalTime:      fmtDuration(time.Duration(newStats.TotalTimeSeconds) * time.Second), // Note: this is base total, client adds current
						LongestStreak:  fmtDuration(time.Duration(newStats.LongestStreakSeconds) * time.Second),
						FirstStartTime: firstStart,
						LastEndTime:    lastEnd,
						IsActive:       newIsActive,
					},
				}
				globalHub.sendToSubscriber(sub, statsMsg)
			}

		case MessageTypeStopTimer:
			// 2. Call DB Stop
			err := models.EndSession(hf.DB, sub.user.ID, 1)
			if err != nil {
				globalHub.logf("Error stopping session for user %s: %v", sub.user.Name, err)
			}
			globalHub.logf("User %s STOPPED timer", sub.user.Name)

			// Broadcast new stats (update Total, Streak, EndTime)
			newStats, newIsActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, 1)
			if newStats != nil {
				fmtDuration := func(d time.Duration) string {
					h := int(d.Hours())
					m := int(d.Minutes()) % 60
					s := int(d.Seconds()) % 60
					return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
				}

				firstStart := "--:--"
				if newStats.FirstStartTime != nil {
					firstStart = *newStats.FirstStartTime
				}
				lastEnd := "--:--"
				if newStats.LastEndTime != nil {
					lastEnd = *newStats.LastEndTime
				}

				statsMsg := WebSocketMessage{
					Type: MessageTypeDailyStats,
					Data: DailyStatsUpdate{
						UserID:         uint(sub.user.ID),
						TotalTime:      fmtDuration(time.Duration(newStats.TotalTimeSeconds) * time.Second),
						LongestStreak:  fmtDuration(time.Duration(newStats.LongestStreakSeconds) * time.Second),
						FirstStartTime: firstStart,
						LastEndTime:    lastEnd,
						IsActive:       newIsActive,
					},
				}
				globalHub.sendToSubscriber(sub, statsMsg)
			}
		}
	}

	// Broadcast to all users that someone left
	leaveMsg := WebSocketMessage{
		Type: MessageTypeUserLeft,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	globalHub.broadcast(leaveMsg, nil)

	return nil
}
