(() => {
  let ws = null;
  const myTimerEl = document.getElementById("myTimer");
  const resumeBtn = document.getElementById("resumeBtn");
  const pauseBtn = document.getElementById("pauseBtn");
  const usersListEl = document.getElementById("usersList");
  const statusEl = document.getElementById("connectionStatus");

  let myTimer = 0;
  let myInterval = null;
  let isStudying = false;
  let currentUserId = null; // Will be set from user_list message

  function dial() {
    const conn = new WebSocket(
      `ws://${location.host}/studyroom/${COURSE_NAME}/subscribe`
    );

    conn.addEventListener("close", (ev) => {
      console.log(
        `WebSocket Disconnected code: ${ev.code}, reason: ${ev.reason}`
      );
      statusEl.textContent = "Disconnected";
      statusEl.style.color = "red";

      if (ev.code !== 1001) {
        console.log("Reconnecting in 1s");
        setTimeout(dial, 1000);
      }
    });

    conn.addEventListener("open", (ev) => {
      console.log(`WebSocket connected for course: ${COURSE_NAME}`);
      statusEl.textContent = "Connected";
      statusEl.style.color = "green";
      ws = conn;
    });

    conn.addEventListener("message", (ev) => {
      try {
        const message = JSON.parse(ev.data);
        handleMessage(message);
      } catch (err) {
        console.error("Error parsing message:", err);
      }
    });

    conn.addEventListener("error", (ev) => {
      console.error("WebSocket error:", ev);
      statusEl.textContent = "Error";
      statusEl.style.color = "red";
    });
  }

  function handleMessage(message) {
    console.log("Received message:", message);

    switch (message.type) {
      case "user_list":
        renderUsers(message.data);
        break;
      case "user_joined":
        addUser(message.data);
        break;
      case "user_left":
        removeUser(message.data.userId);
        break;
      default:
        console.warn("Unknown message type:", message.type);
    }
  }

  function formatTime(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return `${String(h).padStart(2, "0")}:${String(m).padStart(
      2,
      "0"
    )}:${String(s).padStart(2, "0")}`;
  }

  function renderUsers(users) {
    const userCountEl = document.getElementById("userCount");

    if (!users || users.length === 0) {
      userCountEl.textContent = "0";
      usersListEl.innerHTML = `<p>No one is studying yet.</p>`;
      return;
    }

    userCountEl.textContent = users.length;
    usersListEl.innerHTML = users.map((user) => createUserCard(user)).join("");
  }

  function createUserCard(user) {
    // Determine if this is the current user (first user in list is usually "you")
    const isMe = currentUserId === user.userId;

    return `
      <div data-user-id="${
        user.userId
      }" style="padding: 10px; border-bottom: 1px solid #ccc;">
        <div style="font-weight: bold;">${user.userName}${
      isMe ? " (You)" : ""
    }</div>
        <div style="color: #666; font-size: 0.9em;">Studying</div>
      </div>
    `;
  }

  function addUser(user) {
    const existingCard = document.querySelector(
      `[data-user-id="${user.userId}"]`
    );
    if (existingCard) {
      return; // User already in list
    }

    const emptyState = usersListEl.querySelector("p");
    if (emptyState) emptyState.remove();

    usersListEl.insertAdjacentHTML("beforeend", createUserCard(user));

    const allUsers = usersListEl.querySelectorAll("[data-user-id]");
    document.getElementById("userCount").textContent = allUsers.length;
  }

  function removeUser(userId) {
    const card = document.querySelector(`[data-user-id="${userId}"]`);
    if (card) card.remove();

    const allUsers = usersListEl.querySelectorAll("[data-user-id]");
    if (allUsers.length === 0) {
      renderUsers([]);
    } else {
      document.getElementById("userCount").textContent = allUsers.length;
    }
  }

  function startStudying() {
    isStudying = true;
    resumeBtn.style.display = "none";
    pauseBtn.style.display = "inline-block";

    myInterval = setInterval(() => {
      myTimer++;
      myTimerEl.textContent = formatTime(myTimer);
    }, 1000);
  }

  function pauseStudying() {
    isStudying = false;
    resumeBtn.style.display = "inline-block";
    pauseBtn.style.display = "none";

    if (myInterval) {
      clearInterval(myInterval);
      myInterval = null;
    }
  }

  resumeBtn.addEventListener("click", startStudying);
  pauseBtn.addEventListener("click", pauseStudying);

  // Start everything
  dial();
  startStudying();
})();
