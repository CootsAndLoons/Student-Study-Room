const dialog = document.getElementById("dialog");
const showBtn = document.getElementById("showDialog");
const cancelBtn = document.getElementById("cancelBtn");
const form = document.getElementById("subjectForm");
const subjectsList = document.getElementById("subjectsList");
const totalStudyTimeEl = document.getElementById("total-study-time");

showBtn.addEventListener("click", () => {
  dialog.showModal();
});

cancelBtn.addEventListener("click", () => {
  dialog.close();
  form.reset();
});

dialog.addEventListener("click", (e) => {
  if (e.target === dialog) {
    dialog.close();
    form.reset();
  }
});

//submit the subject to the backend
form.addEventListener("submit", async (e) => {
  e.preventDefault();

  const formData = new FormData(form);
  const data = {
    name: formData.get("name"),
  };

  try {
    const response = await fetch("/app", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(data),
    });

    if (response.ok) {
      const subject = await response.json();

      // Remove "no subjects" message if it exists
      const noSubjectsMsg = subjectsList.querySelector("p");
      if (noSubjectsMsg) {
        noSubjectsMsg.remove();
      }

      const subjectDiv = document.createElement("div");
      subjectDiv.className = "subject-item";
      subjectDiv.setAttribute("data-id", subject.id);
      subjectDiv.innerHTML = `
        <div class="subject-item-header">
          <h3>${subject.name}</h3>
          <span class="subject-time" data-subject-id="${subject.id}">00:00:00</span>
        </div>
      `;
      subjectsList.appendChild(subjectDiv);

      dialog.close();
      form.reset();
    } else {
      const errorText = await response.text();
      if (response.status === 409) {
        alert("Subject name has to be unique. Please use a different name.");
      } else {
        alert("Failed to add subject: " + errorText);
      }
      return;
    }
  } catch (error) {
    console.log(`Network error: ${error.message}`);
  }
});

// ===== NEW: Load and display today's study times =====
async function loadTodayStats() {
  try {
    const response = await fetch("/app/stats");
    if (!response.ok) {
      console.error("Failed to load stats");
      return;
    }

    const data = await response.json();

    // Update total study time
    totalStudyTimeEl.textContent = formatTime(data.totalSeconds);

    // Update each subject's time
    data.subjectStats.forEach((stat) => {
      const subjectTimeEl = document.querySelector(
        `.subject-time[data-subject-id="${stat.subjectId}"]`,
      );
      if (subjectTimeEl) {
        subjectTimeEl.textContent = formatTime(stat.seconds);
      }
    });
  } catch (error) {
    console.error("Error loading stats:", error);
  }
}

// Format seconds to HH:MM:SS
function formatTime(seconds) {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  return `${pad(h)}:${pad(m)}:${pad(s)}`;
}

function pad(n) {
  return String(n).padStart(2, "0");
}

// Load stats on page load
loadTodayStats();

// Optionally: Refresh stats every 30 seconds
setInterval(loadTodayStats, 30000);

export { dialog, showBtn, cancelBtn, form, subjectsList };
