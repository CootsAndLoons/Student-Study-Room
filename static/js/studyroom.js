// Study Room WebSocket Client - COMPLETE FIX
(() => {
  let ws = null;
  let myUserId = null;
  let timerStartedAt = null; // When did I start studying (from SERVER timestamp)
  let otherUsersTimers = {}; // { startedAtMs, accumulatedSeconds, element }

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

      // Always send start_timer - backend handles existing sessions
      if (subjectId) {
        startStudying(subjectId);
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
    console.log("Received message:", msg.type, msg.data);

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
        if (msg.data.userId === myUserId) {
          // This is MY timer - set from server timestamp
          timerStartedAt = msg.data.startedAtMs;
          console.log(
            "✅ My timer started at:",
            new Date(timerStartedAt),
            "Timestamp:",
            timerStartedAt,
          );
        }

        // ALWAYS track in user list (including myself)
        trackOtherUserTimer(
          msg.data.userId,
          msg.data.startedAtMs,
          msg.data.accumulatedTotalSeconds,
        );
        break;

      case "user_stopped":
        if (msg.data.userId === myUserId) {
          timerStartedAt = null;
          console.log("❌ My timer stopped");
        }
        stopTrackingUser(msg.data.userId);
        break;

      case "daily_stats":
        updateStats(msg.data);
        break;
    }
  }

  function updateStats(data) {
    const userId = data.userId;
    updateStatsElements(userId, data);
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

  // ===== Timer Logic =====
  function startStudying(subjectId) {
    console.log("📤 Sending start_timer for subject:", subjectId);
    ws?.send(
      JSON.stringify({
        type: "start_timer",
        data: { subjectId: subjectId || 0 },
      }),
    );
  }

  function stopStudying() {
    ws?.send(
      JSON.stringify({
        type: "stop_timer",
        data: {},
      }),
    );
    window.location.href = "/app";
  }

  // ===== Timer Update Loop =====
  setInterval(() => {
    const now = Date.now();

    // MY TIMER - Current session only
    if (timerStartedAt) {
      const elapsed = Math.floor((now - timerStartedAt) / 1000);
      myTimerEl.textContent = formatTime(elapsed);

      // Debug log every 5 seconds
      if (elapsed % 5 === 0 && elapsed > 0) {
        console.log("⏱️ My big timer:", elapsed, "seconds");
      }
    } else {
      myTimerEl.textContent = "00:00:00";
    }

    // USER LIST TIMERS - Total time across all subjects (including self)
    for (const userId in otherUsersTimers) {
      const { startedAtMs, accumulatedSeconds, element } =
        otherUsersTimers[userId];
      const currentSession = Math.floor((now - startedAtMs) / 1000);
      const total = accumulatedSeconds + currentSession;
      element.textContent = formatTime(total);

      // Debug log every 5 seconds
      if (currentSession % 5 === 0 && currentSession > 0) {
        const isSelf = parseInt(userId) === myUserId ? "(SELF)" : "";
        console.log(
          `👤 User ${userId} ${isSelf} card timer: ${total}s (${accumulatedSeconds}s accumulated + ${currentSession}s current)`,
        );
      }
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
  function trackOtherUserTimer(userId, startedAtMs, accumulatedSeconds) {
    const isSelf = userId === myUserId ? "(SELF)" : "";
    console.log(
      `👥 Tracking user ${userId} ${isSelf}: started=${new Date(startedAtMs)}, accumulated=${accumulatedSeconds}s`,
    );
    const element = document.getElementById(`timer-${userId}`);
    if (element) {
      otherUsersTimers[userId] = {
        startedAtMs,
        accumulatedSeconds: accumulatedSeconds || 0,
        element,
      };
    } else {
      console.warn(`⚠️ Timer element not found for user ${userId}`);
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
