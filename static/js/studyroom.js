// Study Room WebSocket Client - SIMPLIFIED
(() => {
  let ws = null;
  let myUserId = null;
  let timerStartedAt = null; // When did I start studying (locally)
  let accumulatedSeconds = 0; // Total seconds studied today (from server)
  let otherUsersTimers = {}; // userId -> { startedAtMs, element }

  // DOM elements
  const myTimerEl = document.getElementById("myTimer");
  const pauseBtn = document.getElementById("pauseBtn");
  const usersListEl = document.getElementById("usersList");

  // ===== WebSocket Setup =====
  function connectWebSocket() {
    const subjectId = getSubjectIdFromUrl();
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";

    ws = new WebSocket(
      `${protocol}//${location.host}/studyroom/${COURSE_NAME}/subscribe?subject=${subjectId}`,
    );

    ws.addEventListener("open", () => {
      console.log(`WebSocket connected with subjectID: ${subjectId}`);

      if (subjectId) {
        startStudying(subjectId); // ✅ NOW safe
      }
    });

    ws.addEventListener("message", (event) => {
      const msg = JSON.parse(event.data);
      handleMessage(msg);
    });

    ws.addEventListener("close", (event) => {
      if (event.code !== 1001) {
        setTimeout(connectWebSocket, 1000);
      }
    });

    ws.addEventListener("error", (err) => console.error("WS error:", err));
  }

  // ===== Message Handlers =====
  function handleMessage(msg) {
    switch (msg.type) {
      case "user_list":
        if (msg.data?.length > 0) {
          myUserId = msg.data[msg.data.length - 1].userId;
        }
        renderUsers(msg.data);
        break;

      case "user_joined":
        addUser(msg.data);
        break;

      case "user_left":
        removeUser(msg.data.userId);
        break;

      case "user_started":
        trackOtherUserTimer(msg.data.userId, msg.data.startedAtMs);
        break;

      case "user_stopped":
        stopTrackingUser(msg.data.userId);
        break;

      case "daily_stats":
        updateStats(msg.data);
        break;
    }
  }

  function updateStats(data) {
    // Update stats display for any user
    const userId = data.userId;
    updateStatsElements(userId, data);

    // If it's MY stats, also update accumulated time
    if (userId === myUserId) {
      accumulatedSeconds = parseTimeToSeconds(data.totalTime);
    }
  }

  function updateStatsElements(userId, data) {
    const els = {
      total: document.getElementById(`total-${userId}`),
      streak: document.getElementById(`streak-${userId}`),
      start: document.getElementById(`start-${userId}`),
      end: document.getElementById(`end-${userId}`),
    };

    if (els.total) els.total.textContent = data.totalTime;
    if (els.streak) els.streak.textContent = data.longestStreak;
    if (els.start) els.start.textContent = data.firstStartTime;
    if (els.end) els.end.textContent = data.lastEndTime;

    // Update my personal stats section
    if (userId === myUserId) {
      document.getElementById("dailyTotal").textContent = data.totalTime;
      document.getElementById("maxStreak").textContent = data.longestStreak;
      document.getElementById("firstStart").textContent = data.firstStartTime;

      const lastEnd = document.getElementById("lastEnd");
      if (lastEnd) lastEnd.textContent = data.lastEndTime;
    }
  }

  // ===== Timer Logic (MUCH SIMPLER) =====
  function startStudying(subjectId) {
    // Tell server we're starting
    ws?.send(
      JSON.stringify({
        type: "start_timer",
        data: { subjectId: subjectId || 0 },
      }),
    );
    console.log("timer started");

    // Start local timer
    timerStartedAt = Date.now();
  }

  function stopStudying() {
    // Tell server we're stopping
    ws?.send(
      JSON.stringify({
        type: "stop_timer",
        data: {},
      }),
    );

    // Redirect back to app
    window.location.href = "/app";
  }

  // ===== Global Timer Update (Every Second) =====
  setInterval(() => {
    const now = Date.now();

    // Update MY timer
    if (timerStartedAt) {
      const currentSessionSeconds = Math.floor((now - timerStartedAt) / 1000);
      const totalSeconds = accumulatedSeconds + currentSessionSeconds;
      myTimerEl.textContent = formatTime(totalSeconds);
    }

    // Update OTHER users' timers
    for (const userId in otherUsersTimers) {
      const { startedAtMs, element } = otherUsersTimers[userId];
      const elapsed = Math.floor((now - startedAtMs) / 1000);
      element.textContent = formatTime(elapsed);
    }
  }, 1000);

  // ===== User List Management =====
  function renderUsers(users) {
    document.getElementById("userCount").textContent = users.length;
    usersListEl.innerHTML = users.map(createUserCard).join("");
  }

  function createUserCard(user) {
    const pic = user.profilePicture || "/static/images/cat1.jpeg";
    return `
      <div class="user-card" data-user-id="${user.userId}">
        <div class="user-card-header">
          <img src="${pic}" alt="${user.userName}" class="user-avatar" />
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
    if (document.querySelector(`[data-user-id="${user.userId}"]`)) return;

    const emptyMsg = usersListEl.querySelector("p");
    if (emptyMsg) emptyMsg.remove();

    usersListEl.insertAdjacentHTML("beforeend", createUserCard(user));
    updateUserCount();
  }

  function removeUser(userId) {
    document.querySelector(`[data-user-id="${userId}"]`)?.remove();
    stopTrackingUser(userId);

    if (usersListEl.querySelectorAll("[data-user-id]").length === 0) {
      usersListEl.innerHTML = "<p>No one is studying yet.</p>";
    }
    updateUserCount();
  }

  function updateUserCount() {
    const count = usersListEl.querySelectorAll("[data-user-id]").length;
    document.getElementById("userCount").textContent = count;
  }

  // ===== Other Users' Timer Tracking =====
  function trackOtherUserTimer(userId, startedAtMs) {
    const element = document.getElementById(`timer-${userId}`);
    if (element) {
      otherUsersTimers[userId] = { startedAtMs, element };
    }
  }

  function stopTrackingUser(userId) {
    delete otherUsersTimers[userId];
    const element = document.getElementById(`timer-${userId}`);
    if (element) element.textContent = "00:00:00";
  }

  // ===== Global Toggle Function =====
  window.toggleUserStats = function (userId) {
    const statsDiv = document.getElementById(`stats-${userId}`);
    const btn = statsDiv
      .closest(".user-card")
      .querySelector(".stats-toggle-btn");

    if (statsDiv.style.display === "none") {
      statsDiv.style.display = "block";
      btn.textContent = "Hide Stats";

      // Request stats from server
      ws?.send(
        JSON.stringify({
          type: "request_user_stats",
          data: { userId },
        }),
      );
    } else {
      statsDiv.style.display = "none";
      btn.textContent = "Stats";
    }
  };

  // ===== Utilities =====
  function getSubjectIdFromUrl() {
    const params = new URLSearchParams(window.location.search);
    return params.get("subject") ? parseInt(params.get("subject")) : null;
  }

  function formatTime(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return `${pad(h)}:${pad(m)}:${pad(s)}`;
  }

  function pad(n) {
    return String(n).padStart(2, "0");
  }

  function parseTimeToSeconds(timeStr) {
    if (!timeStr || timeStr === "--:--:--") return 0;
    const [h, m, s] = timeStr.split(":").map(Number);
    return h * 3600 + m * 60 + s;
  }

  // ===== Initialize =====
  pauseBtn.addEventListener("click", stopStudying);
  connectWebSocket();
})();
