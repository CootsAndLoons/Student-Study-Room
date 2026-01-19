const dialog = document.getElementById("dialog");
const showBtn = document.getElementById("showDialog");
const cancelBtn = document.getElementById("cancelBtn");
const form = document.getElementById("subjectForm");
const subjectsList = document.getElementById("subjectsList");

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

export { dialog, showBtn, cancelBtn, form, subjectsList };
