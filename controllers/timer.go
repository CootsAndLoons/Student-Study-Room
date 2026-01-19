package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"time"

	"github.com/coder/websocket"
)

type subscriber struct {
	user *models.User
	conn *websocket.Conn
}

// Message types
type MessageType string

const (
	MessageTypeUserJoined  MessageType = "user_joined"
	MessageTypeUserLeft    MessageType = "user_left"
	MessageTypeUserList    MessageType = "user_list"
	MessageTypeUserStarted MessageType = "user_started" // NEW: user started studying
	MessageTypeUserStopped MessageType = "user_stopped" // NEW: user stopped studying
	MessageTypeStartTimer  MessageType = "start_timer"
	MessageTypeStopTimer   MessageType = "stop_timer"
	MessageTypeDailyStats  MessageType = "daily_stats"
)

type WebSocketMessage struct {
	Type MessageType `json:"type"`
	Data interface{} `json:"data"`
}

type UserInfo struct {
	UserID         uint   `json:"userId"`
	UserName       string `json:"userName"`
	ProfilePicture string `json:"profilePicture,omitempty"`
}

// NEW: Simplified timer sync - just send timestamp when they started
type UserStartedData struct {
	UserID      uint  `json:"userId"`
	StartedAtMs int64 `json:"startedAtMs"` // Unix timestamp in milliseconds
}

type UserStoppedData struct {
	UserID uint `json:"userId"`
}

type StartTimerMessage struct {
	SubjectID int `json:"subjectId"`
}

type DailyStatsUpdate struct {
	UserID         uint   `json:"userId"`
	TotalTime      string `json:"totalTime"`
	LongestStreak  string `json:"longestStreak"`
	FirstStartTime string `json:"firstStartTime"`
	LastEndTime    string `json:"lastEndTime"`
	IsActive       bool   `json:"isActive"`
}

func (hf *HandlerFactory) SubscribeHandler(w http.ResponseWriter, r *http.Request) {

	err := handleSubscription(hf, w, r)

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

func handleSubscription(hf *HandlerFactory, w http.ResponseWriter, r *http.Request) error {
	userCtx := customContext.GetUserContext(r.Context())

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return err
	}
	defer conn.CloseNow()

	sub := &subscriber{
		user: userCtx,
		conn: conn,
	}

	hf.Hub.addSubscriber(sub)
	defer func() {
		hf.Hub.removeSubscriber(sub)

		// Auto-pause on disconnect
		if err := models.EndSession(hf.DB, sub.user.ID, 1); err != nil {
			hf.Hub.logf("Error auto-pausing for user %s: %v", sub.user.Name, err)
		}

		// Broadcast that user stopped
		stopMsg := WebSocketMessage{
			Type: MessageTypeUserStopped,
			Data: UserStoppedData{UserID: uint(sub.user.ID)},
		}
		hf.Hub.broadcast(stopMsg, nil)

		hf.Hub.logf("User %s disconnected - Auto-pausing", sub.user.Name)
	}()

	courseName := r.PathValue("course")
	hf.Hub.logf("User %s (ID: %d) joined course: %s", sub.user.Name, sub.user.ID, courseName)

	// Fetch today's stats
	stats, isActive, activeSession, err := models.GetTodayStats(hf.DB, sub.user.ID, 1)
	if err != nil {
		hf.Hub.logf("Error fetching stats for user %s: %v", sub.user.Name, err)
	}

	// Send current user list
	userList := hf.Hub.getUserList()
	msg := WebSocketMessage{
		Type: MessageTypeUserList,
		Data: userList,
	}
	if err := hf.Hub.sendToSubscriber(sub, msg); err != nil {
		hf.Hub.logf("Error sending user list: %v", err)
	}

	// Send initial daily stats
	sendDailyStats(hf, sub, stats, isActive)

	// If user has an active session, broadcast that they're studying
	if isActive && activeSession != nil {
		startTime, _ := time.Parse(time.RFC3339, activeSession.StartTime)
		startMsg := WebSocketMessage{
			Type: MessageTypeUserStarted,
			Data: UserStartedData{
				UserID:      uint(sub.user.ID),
				StartedAtMs: startTime.UnixMilli(),
			},
		}
		// Send to everyone (including self) so they know this user is studying
		hf.Hub.broadcast(startMsg, nil)
		hf.Hub.sendToSubscriber(sub, startMsg)
	}

	// Broadcast to others that someone joined
	joinMsg := WebSocketMessage{
		Type: MessageTypeUserJoined,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	hf.Hub.broadcast(joinMsg, sub)

	// Read messages from client
	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			hf.Hub.logf("User %s disconnected: %v", sub.user.Name, err)
			break
		}

		var rawMsg map[string]interface{}
		if err := json.Unmarshal(data, &rawMsg); err != nil {
			hf.Hub.logf("[ERROR] Failed to unmarshal message from %s: %v", sub.user.Name, err)
			continue
		}

		msgType, ok := rawMsg["type"].(string)
		if !ok {
			hf.Hub.logf("[WARN] Message from %s has no type", sub.user.Name)
			continue
		}

		hf.Hub.logf("[DEBUG] Processing '%s' from %s", msgType, sub.user.Name)

		switch MessageType(msgType) {
		case MessageTypeStartTimer:
			handleStartTimer(hf, sub, rawMsg["data"])
		case MessageTypeStopTimer:
			handleStopTimer(hf, sub)
		}
	}

	// Broadcast that user left
	leaveMsg := WebSocketMessage{
		Type: MessageTypeUserLeft,
		Data: UserInfo{
			UserID:   uint(sub.user.ID),
			UserName: sub.user.Name,
		},
	}
	hf.Hub.broadcast(leaveMsg, nil)

	return nil
}

func handleStartTimer(hf *HandlerFactory, sub *subscriber, data interface{}) {
	// Parse input data
	var input StartTimerMessage
	if data != nil {
		jsonData, _ := json.Marshal(data)
		_ = json.Unmarshal(jsonData, &input)
	}

	subjectID := input.SubjectID
	if subjectID == 0 {
		subjectID = 1 // Default fallback if not provided
	}

	// Start DB session
	session, err := models.StartSession(hf.DB, sub.user.ID, subjectID)
	if err != nil {
		hf.Hub.logf("Error starting session for user %s: %v", sub.user.Name, err)
		return
	}

	hf.Hub.logf("User %s STARTED timer for subject %d", sub.user.Name, subjectID)

	// Parse start time
	startTime, _ := time.Parse(time.RFC3339, session.StartTime)

	// Broadcast to everyone that this user started studying
	startMsg := WebSocketMessage{
		Type: MessageTypeUserStarted,
		Data: UserStartedData{
			UserID:      uint(sub.user.ID),
			StartedAtMs: startTime.UnixMilli(),
		},
	}
	hf.Hub.broadcast(startMsg, nil)
	hf.Hub.sendToSubscriber(sub, startMsg)

	// Send updated stats to user
	stats, isActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, 1)
	sendDailyStats(hf, sub, stats, isActive)
}

func handleStopTimer(hf *HandlerFactory, sub *subscriber) {
	// End DB session
	err := models.EndSession(hf.DB, sub.user.ID, 1)
	if err != nil {
		hf.Hub.logf("Error stopping session for user %s: %v", sub.user.Name, err)
		return
	}

	hf.Hub.logf("User %s STOPPED timer", sub.user.Name)

	// Broadcast to everyone that this user stopped
	stopMsg := WebSocketMessage{
		Type: MessageTypeUserStopped,
		Data: UserStoppedData{UserID: uint(sub.user.ID)},
	}
	hf.Hub.broadcast(stopMsg, nil)

	// Send updated stats to user
	stats, isActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, 1)
	sendDailyStats(hf, sub, stats, isActive)
}

func sendDailyStats(hf *HandlerFactory, sub *subscriber, stats *models.DailyStudyStat, isActive bool) {
	if stats == nil {
		return
	}

	fmtDuration := func(seconds int) string {
		h := seconds / 3600
		m := (seconds % 3600) / 60
		s := seconds % 60
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}

	firstStart := "--:--"
	if stats.FirstStartTime != nil {
		firstStart = *stats.FirstStartTime
	}

	lastEnd := "--:--"
	if stats.LastEndTime != nil {
		lastEnd = *stats.LastEndTime
	}

	statsMsg := WebSocketMessage{
		Type: MessageTypeDailyStats,
		Data: DailyStatsUpdate{
			UserID:         uint(sub.user.ID),
			TotalTime:      fmtDuration(stats.TotalTimeSeconds),
			LongestStreak:  fmtDuration(stats.LongestStreakSeconds),
			FirstStartTime: firstStart,
			LastEndTime:    lastEnd,
			IsActive:       isActive,
		},
	}
	hf.Hub.sendToSubscriber(sub, statsMsg)
}
