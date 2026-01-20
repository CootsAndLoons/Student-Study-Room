package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"time"

	"github.com/coder/websocket"
)

type subscriber struct {
	user      *models.User
	conn      *websocket.Conn
	SubjectID int `json:"subjectId"`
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

type UserStartedData struct {
	UserID                  uint  `json:"userId"`
	StartedAtMs             int64 `json:"startedAtMs"`
	AccumulatedTotalSeconds int   `json:"accumulatedTotalSeconds"`
}

type UserStoppedData struct {
	UserID uint `json:"userId"`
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

	subjectIDStr := r.URL.Query().Get("subject")
	subjectID, err := strconv.Atoi(subjectIDStr)
	if err != nil || subjectID <= 0 {
		return fmt.Errorf("missing or invalid subject ID")
	}
	sub := &subscriber{
		user:      userCtx,
		conn:      conn,
		SubjectID: subjectID,
	}

	hf.Hub.addSubscriber(sub)
	defer func() {
		hf.Hub.removeSubscriber(sub)
	}()

	courseName := r.PathValue("course")
	hf.Hub.logf("User %s (ID: %d) joined course: %s", sub.user.Name, sub.user.ID, courseName)

	stats, isActive, activeSession, err := models.GetTodayStats(hf.DB, sub.user.ID, subjectID)
	if err != nil {
		hf.Hub.logf("Error fetching stats for user %s: %v", sub.user.Name, err)
	}

	userList := hf.Hub.getUserList()
	msg := WebSocketMessage{
		Type: MessageTypeUserList,
		Data: userList,
	}
	if err := hf.Hub.sendToSubscriber(sub, msg); err != nil {
		hf.Hub.logf("Error sending user list: %v", err)
	}

	// Extract user IDs from the user list (all users in this course room)
	userIDs := make([]int, 0, len(userList))
	for _, userInfo := range userList {
		userIDs = append(userIDs, int(userInfo.UserID))
	}

	// Fetch all active sessions for users in this course room
	activeSessions, err := models.GetActiveSessionsForUsers(hf.DB, userIDs)
	if err != nil {
		hf.Hub.logf("Error fetching active sessions: %v", err)
	}

	// Send each active session to the new subscriber
	for _, s := range activeSessions {
		// Do not replay own session
		if s.UserID == sub.user.ID {
			continue
		}

		startTime, err := time.Parse(time.RFC3339, s.StartTime)
		if err != nil {
			continue
		}

		totalSeconds, err := models.GetTodayTotalStats(hf.DB, s.UserID)
		if err != nil {
			hf.Hub.logf("Error fetching total stats for user %d: %v", s.UserID, err)
			totalSeconds = 0
		}

		msg := WebSocketMessage{
			Type: MessageTypeUserStarted,
			Data: UserStartedData{
				UserID:                  uint(s.UserID),
				StartedAtMs:             startTime.UnixMilli(),
				AccumulatedTotalSeconds: totalSeconds,
			},
		}

		hf.Hub.sendToSubscriber(sub, msg)
	}

	// Send initial daily stats
	sendDailyStats(hf, sub, stats, isActive)

	// If user has an active session, broadcast that they're studying
	if isActive && activeSession != nil {
		startTime, _ := time.Parse(time.RFC3339, activeSession.StartTime)

		totalSeconds, err := models.GetTodayTotalStats(hf.DB, sub.user.ID)
		if err != nil {
			hf.Hub.logf("Error fetching total stats: %v", err)
			totalSeconds = 0
		}

		startMsg := WebSocketMessage{
			Type: MessageTypeUserStarted,
			Data: UserStartedData{
				UserID:                  uint(sub.user.ID),
				StartedAtMs:             startTime.UnixMilli(),
				AccumulatedTotalSeconds: totalSeconds,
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
	// DO WE NEED THIS?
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
			handleStartTimer(hf, sub)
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

func handleStartTimer(hf *HandlerFactory, sub *subscriber) {
	// Check if user already has an active session for this subject
	_, isActive, existingSession, err := models.GetTodayStats(hf.DB, sub.user.ID, sub.SubjectID)

	// If already active, just broadcast the existing session
	if isActive && existingSession != nil {
		hf.Hub.logf("User %s already has active session for subject %d", sub.user.Name, sub.SubjectID)

		startTime, _ := time.Parse(time.RFC3339, existingSession.StartTime)
		totalSeconds, _ := models.GetTodayTotalStats(hf.DB, sub.user.ID)

		startMsg := WebSocketMessage{
			Type: MessageTypeUserStarted,
			Data: UserStartedData{
				UserID:                  uint(sub.user.ID),
				StartedAtMs:             startTime.UnixMilli(),
				AccumulatedTotalSeconds: totalSeconds,
			},
		}
		hf.Hub.sendToSubscriber(sub, startMsg)
		return
	}

	// Start new session
	session, err := models.StartSession(hf.DB, sub.user.ID, sub.SubjectID)
	if err != nil {
		hf.Hub.logf("Error starting session for user %s: %v", sub.user.Name, err)
		return
	}

	hf.Hub.logf("User %s STARTED timer for subject %d", sub.user.Name, sub.SubjectID)

	startTime, _ := time.Parse(time.RFC3339, session.StartTime)

	totalSeconds, err := models.GetTodayTotalStats(hf.DB, sub.user.ID)
	if err != nil {
		hf.Hub.logf("Error fetching total stats: %v", err)
		totalSeconds = 0
	}

	// Broadcast to everyone that this user started studying
	startMsg := WebSocketMessage{
		Type: MessageTypeUserStarted,
		Data: UserStartedData{
			UserID:                  uint(sub.user.ID),
			StartedAtMs:             startTime.UnixMilli(),
			AccumulatedTotalSeconds: totalSeconds,
		},
	}
	hf.Hub.broadcast(startMsg, nil)

	// Send updated stats to user
	stats, isActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, sub.SubjectID)
	sendDailyStats(hf, sub, stats, isActive)
}

func handleStopTimer(hf *HandlerFactory, sub *subscriber) {
	// End DB session
	err := models.EndSession(hf.DB, sub.user.ID, sub.SubjectID)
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
	stats, isActive, _, _ := models.GetTodayStats(hf.DB, sub.user.ID, sub.SubjectID)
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
