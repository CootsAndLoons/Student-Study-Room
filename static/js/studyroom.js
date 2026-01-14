// Study Room WebSocket Client
(() => {
  // WebSocket connection
  let ws = null;

  // DOM elements
  const myTimerEl = document.getElementById("myTimer");
  const resumeBtn = document.getElementById("resumeBtn");
  const pauseBtn = document.getElementById("pauseBtn");
  const usersListEl = document.getElementById("usersList");
  const statusEl = document.getElementById("connectionStatus");

  // Timer state
  let myTimer = 0;
  let myInterval = null;
  let isStudying = false;
  let myUserId = null;
  let userTimers = {}; // Track all user timers
  // We will initialize from server
  let hasInitialized = false;

  // ===== WebSocket Connection Management =====

  function connectWebSocket() {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const conn = new WebSocket(
      `${protocol}//${location.host}/studyroom/${COURSE_NAME}/subscribe`
    );

    conn.addEventListener("open", () => {
      console.log(`WebSocket connected for course: ${COURSE_NAME}`);
      updateConnectionStatus("Connected", "green");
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
      console.log(`WebSocket closed: code=${event.code}, reason=${event.reason}`);
      updateConnectionStatus("Disconnected", "red");

      // Auto-reconnect if not a normal closure
      if (event.code !== 1001) {
        console.log("Reconnecting in 1s...");
        setTimeout(connectWebSocket, 1000);
      }
    });

    conn.addEventListener("error", (event) => {
      console.error("WebSocket error:", event);
      updateConnectionStatus("Error", "red");
    });
  }

  function updateConnectionStatus(text, color) {
    statusEl.textContent = text;
    statusEl.style.color = color;
  }

  // ===== Message Handling =====

  function handleMessage(message) {
    console.log("[DEBUG] Received message:", message);
    console.log("[DEBUG] Current state - isStudying:", isStudying, "myUserId:", myUserId);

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
      case "timer_update":
        updateUserTimer(message.data.userId, message.data.seconds);
        // If it's me, sync my local timer display just in case (e.g. initial load)
        if (myUserId && message.data.userId === myUserId && !isStudying) {
             myTimer = message.data.seconds;
             myTimerEl.textContent = formatTime(myTimer);
        }
        break;
      case "daily_stats":
        // Update stats UI
        if (myUserId && message.data.userId === myUserId) {
            console.log("[DEBUG] Received daily_stats for me:", message.data);
            document.getElementById("dailyTotal").textContent = message.data.totalTime;
            document.getElementById("maxStreak").textContent = message.data.longestStreak;
            document.getElementById("firstStart").textContent = message.data.firstStartTime;
            if (document.getElementById("lastEnd")) {
                document.getElementById("lastEnd").textContent = message.data.lastEndTime;
            }
            
            // Handle initialization active state
            if (!hasInitialized) {
                console.log("[DEBUG] Initializing state from server stats. isActive:", message.data.isActive);
                myTimerEl.textContent = formatTime(myTimer); // Ensure 0 or current is shown
                hasInitialized = true;
                
                if (message.data.isActive) {
                    console.log("[DEBUG] Server says active, starting local timer");
                    // It's already active (e.g. refresh), so just resume local ticker without sending start_timer
                    startTimerLocal();
                } else {
                    console.log("[DEBUG] Server says inactive, sending start_timer");
                    // Not active, but user wants auto-start on entry
                    startTimer();
                }
            }
        }
        break;
      default:
        console.warn("Unknown message type:", message.type);
    }
  }

  // ===== User List Management =====

  function renderUsers(users) {
    const userCountEl = document.getElementById("userCount");

    if (!users || users.length === 0) {
      userCountEl.textContent = "0";
      usersListEl.innerHTML = `<p>No one is studying yet.</p>`;
      return;
    }

    userCountEl.textContent = users.length;
    usersListEl.innerHTML = users.map(createUserCard).join("");
  }

  function createUserCard(user) {
    const timerValue = userTimers[user.userId] || 0;
    return `
      <div data-user-id="${user.userId}" style="padding: 10px; border-bottom: 1px solid #ccc;">
        <div style="font-weight: bold;">${user.userName}</div>
        <div style="color: #007bff; font-size: 1.1em; font-family: 'Courier New', monospace;" data-timer="${user.userId}">
          ${formatTime(timerValue)}
        </div>
      </div>
    `;
  }

  function addUser(user) {
    // Check if user already exists
    if (document.querySelector(`[data-user-id="${user.userId}"]`)) {
      return;
    }

    // Remove empty state if present
    const emptyState = usersListEl.querySelector("p");
    if (emptyState) {
      emptyState.remove();
    }

    // Add new user card
    usersListEl.insertAdjacentHTML("beforeend", createUserCard(user));

    // Update count
    updateUserCount();
  }

  function removeUser(userId) {
    const card = document.querySelector(`[data-user-id="${userId}"]`);
    if (card) {
      card.remove();
    }

    // Update count or show empty state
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

  function updateUserTimer(userId, seconds) {
    userTimers[userId] = seconds;
    const timerEl = document.querySelector(`[data-timer="${userId}"]`);
    if (timerEl) {
      timerEl.textContent = formatTime(seconds);
    }
  }

  function formatTime(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  }

  function startTimer() {
    console.log("[DEBUG] startTimer called. Sending start_timer msg.");
    // Notify server to start session
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "start_timer", data: {} }));
    }
    startTimerLocal();
  }

  function startTimerLocal() {
    if (isStudying) {
        console.log("[DEBUG] startTimerLocal called but already studying. Ignoring.");
        return;
    }
    console.log("[DEBUG] Starting local timer interval.");
    isStudying = true;
    resumeBtn.style.display = "none";
    pauseBtn.style.display = "inline-block";

    myInterval = setInterval(() => {
      myTimer++;
      myTimerEl.textContent = formatTime(myTimer);
      
      // Send timer update to server
      if (ws && ws.readyState === WebSocket.OPEN && myUserId) {
        const update = {
           type: "timer_update",
           data: {
             userId: myUserId,
             seconds: myTimer
           }
        };
        ws.send(JSON.stringify(update));
      }
    }, 1000);
  }

  function pauseTimer() {
    console.log("[DEBUG] pauseTimer called. Sending stop_timer msg.");
    isStudying = false;
    resumeBtn.style.display = "inline-block";
    pauseBtn.style.display = "none";

    // Notify server to stop session
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "stop_timer", data: {} }));
    }

    if (myInterval) {
      clearInterval(myInterval);
      myInterval = null;
    }
  }

  resumeBtn.addEventListener("click", startTimer);
  pauseBtn.addEventListener("click", pauseTimer);

  // Connect to WebSocket 
  connectWebSocket();
  // startTimer(); // Don't auto-start, wait for user action or sync
})();
