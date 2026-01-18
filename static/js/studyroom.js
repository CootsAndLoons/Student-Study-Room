// Study Room WebSocket Client - Refactored with Global Timer
(() => {
  // WebSocket connection
  let ws = null;

  // DOM elements
  const myTimerEl = document.getElementById("myTimer");
  const resumeBtn = document.getElementById("resumeBtn");
  const pauseBtn = document.getElementById("pauseBtn");
  const usersListEl = document.getElementById("usersList");

  // Timer state - SIMPLIFIED
  let myUserId = null;
  let studyingSince = null; // Timestamp when I started (or null if paused)
  let accumulatedTime = 0; // Time accumulated from completed sessions today
  let studyStartTimes = {}; // userId -> timestamp when they started studying

  // ===== Global Timer - Updates ALL user timers =====
  setInterval(() => {
    const now = Date.now();

    // Update my timer
    if (studyingSince !== null) {
      const currentSessionTime = Math.floor((now - studyingSince) / 1000);
      const totalTime = accumulatedTime + currentSessionTime;
      myTimerEl.textContent = formatTime(totalTime);
    }

    // Update all other users' timers
    for (const userId in studyStartTimes) {
      const startTime = studyStartTimes[userId];
      const elapsed = Math.floor((now - startTime) / 1000);
      updateTimerDisplay(userId, elapsed);
    }
  }, 1000);

  // ===== WebSocket Connection Management =====

  function connectWebSocket() {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const conn = new WebSocket(
      `${protocol}//${location.host}/studyroom/${COURSE_NAME}/subscribe`,
    );

    conn.addEventListener("open", () => {
      console.log(`WebSocket connected for course: ${COURSE_NAME}`);
      ws = conn;
    });

    conn.addEventListener("message", (event) => {
      try {
        const message = JSON.parse(event.data);
        handleMessage(message);
      } catch (err) {
        console.error("Error parsing message:", err);
      }
    });

    conn.addEventListener("close", (event) => {
      console.log(
        `WebSocket closed: code=${event.code}, reason=${event.reason}`,
      );
      if (event.code !== 1001) {
        console.log("Reconnecting in 1s...");
        setTimeout(connectWebSocket, 1000);
      }
    });

    conn.addEventListener("error", (event) => {
      console.error("WebSocket error:", event);
    });
  }

  function handleMessage(message) {
    console.log("[DEBUG] Received message:", message);

    switch (message.type) {
      case "user_list":
        // Get my user ID (last user in list is me)
        if (message.data && message.data.length > 0) {
          myUserId = message.data[message.data.length - 1].userId;
        }
        renderUsers(message.data);
        break;

      case "user_joined":
        addUser(message.data);
        break;

      case "user_left":
        removeUser(message.data.userId);
        break;

      case "user_started":
        // Another user started studying
        const { userId, startedAtMs } = message.data;
        studyStartTimes[userId] = startedAtMs;
        console.log(`[DEBUG] User ${userId} started at ${startedAtMs}`);
        break;

      case "user_stopped":
        // Another user stopped studying
        delete studyStartTimes[message.data.userId];
        console.log(`[DEBUG] User ${message.data.userId} stopped`);
        break;

      case "daily_stats":
        updateDailyStats(message.data);
        break;

      default:
        console.warn("Unknown message type:", message.type);
    }
  }

  function updateDailyStats(data) {
    const userId = data.userId;

    // Update stats for any user
    const totalEl = document.getElementById(`total-${userId}`);
    const streakEl = document.getElementById(`streak-${userId}`);
    const startEl = document.getElementById(`start-${userId}`);
    const endEl = document.getElementById(`end-${userId}`);

    if (totalEl) totalEl.textContent = data.totalTime;
    if (streakEl) streakEl.textContent = data.longestStreak;
    if (startEl) startEl.textContent = data.firstStartTime;
    if (endEl) endEl.textContent = data.lastEndTime;

    // Update my personal stats section
    if (myUserId && userId === myUserId) {
      console.log("[DEBUG] Received daily_stats for me:", data);

      document.getElementById("dailyTotal").textContent = data.totalTime;
      document.getElementById("maxStreak").textContent = data.longestStreak;
      document.getElementById("firstStart").textContent = data.firstStartTime;

      const lastEndEl = document.getElementById("lastEnd");
      if (lastEndEl) {
        lastEndEl.textContent = data.lastEndTime;
      }

      // Parse accumulated time from HH:MM:SS format
      accumulatedTime = parseTimeToSeconds(data.totalTime);

      // Handle active session state
      if (data.isActive) {
        console.log("[DEBUG] Server says I'm active, resuming local timer");
        // Server says we're actively studying - start local timer
        studyingSince = Date.now();
        updateButtonState(true);
      } else {
        console.log("[DEBUG] Server says I'm inactive");
        studyingSince = null;
        updateButtonState(false);
      }
    }
  }

  // ===== User List Management =====

  function renderUsers(users) {
    const userCountEl = document.getElementById("userCount");
    userCountEl.textContent = users.length;
    usersListEl.innerHTML = users.map(createUserCard).join("");
  }

  function createUserCard(user) {
    const profilePic = user.profilePicture || "/static/images/cat1.jpeg";
    return `
      <div class="user-card" data-user-id="${user.userId}">
        <div class="user-card-header">
          <img src="${profilePic}" alt="${user.userName}" class="user-avatar" />
          <div class="user-info">
            <div class="user-name">${user.userName}</div>
            <div class="user-timer" id="timer-${user.userId}">00:00:00</div>
          </div>
          <button class="stats-toggle-btn" onclick="toggleUserStats('${user.userId}')">
            Stats
          </button>
        </div>
        <div class="user-stats" id="stats-${user.userId}" style="display: none;">
          <div class="stats-grid">
            <div class="stat-item">
              <div class="stat-label">Total Today</div>
              <div class="stat-value" id="total-${user.userId}">--:--:--</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">Max Streak</div>
              <div class="stat-value" id="streak-${user.userId}">--:--:--</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">Started</div>
              <div class="stat-value" id="start-${user.userId}">--:--</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">Last End</div>
              <div class="stat-value" id="end-${user.userId}">--:--</div>
            </div>
          </div>
        </div>
      </div>
    `;
  }

  function addUser(user) {
    if (document.querySelector(`[data-user-id="${user.userId}"]`)) {
      return;
    }

    const emptyState = usersListEl.querySelector("p");
    if (emptyState) emptyState.remove();

    usersListEl.insertAdjacentHTML("beforeend", createUserCard(user));
    updateUserCount();
  }

  function removeUser(userId) {
    const card = document.querySelector(`[data-user-id="${userId}"]`);
    if (card) card.remove();

    // Clean up their timer tracking
    delete studyStartTimes[userId];

    const allUsers = usersListEl.querySelectorAll("[data-user-id]");
    if (allUsers.length === 0) {
      renderUsers([]);
    } else {
      updateUserCount();
    }
  }

  function updateUserCount() {
    const count = usersListEl.querySelectorAll("[data-user-id]").length;
    document.getElementById("userCount").textContent = count;
  }

  function updateTimerDisplay(userId, seconds) {
    const timerEl = document.getElementById(`timer-${userId}`);
    if (timerEl) {
      timerEl.textContent = formatTime(seconds);
    }
  }

  // ===== Timer Control =====

  function startTimer() {
    console.log("[DEBUG] Starting timer");

    // Send start message to server
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(
        JSON.stringify({
          type: "start_timer",
          data: {},
        }),
      );
    }

    // Start local timer
    studyingSince = Date.now();
    updateButtonState(true);
  }

  function pauseTimer() {
    console.log("[DEBUG] Pausing timer");

    // Send stop message to server
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(
        JSON.stringify({
          type: "stop_timer",
          data: {},
        }),
      );
    }

    // Stop local timer
    studyingSince = null;
    updateButtonState(false);
  }

  function updateButtonState(isStudying) {
    if (isStudying) {
      resumeBtn.style.display = "none";
      pauseBtn.style.display = "inline-block";
    } else {
      resumeBtn.style.display = "inline-block";
      pauseBtn.style.display = "none";
    }
  }

  // ===== Utility Functions =====

  function formatTime(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  }

  function parseTimeToSeconds(timeStr) {
    if (!timeStr || timeStr === "--:--:--") return 0;
    const parts = timeStr.split(":").map(Number);
    return parts[0] * 3600 + parts[1] * 60 + parts[2];
  }

  // Make toggleUserStats globally accessible
  window.toggleUserStats = function (userId) {
    const statsDiv = document.getElementById(`stats-${userId}`);
    const btn = statsDiv
      .closest(".user-card")
      .querySelector(".stats-toggle-btn");

    if (statsDiv.style.display === "none") {
      statsDiv.style.display = "block";
      btn.textContent = "Hide Stats";

      // Request stats from server
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(
          JSON.stringify({
            type: "request_user_stats",
            data: { userId: userId },
          }),
        );
      }
    } else {
      statsDiv.style.display = "none";
      btn.textContent = "Stats";
    }
  };

  // ===== Event Listeners =====

  resumeBtn.addEventListener("click", startTimer);
  pauseBtn.addEventListener("click", pauseTimer);

  // Connect to WebSocket
  connectWebSocket();
})();
