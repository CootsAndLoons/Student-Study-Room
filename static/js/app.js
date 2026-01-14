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

subjectsList.addEventListener("click", (e) => {
    const subjectItem = e.target.closest(".subject-item");
    if (subjectItem) {
        //const subjectId = subjectItem.getAttribute("data-id");
        window.location.href = `/studyroom/{{.Course}}`;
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

      // Add the new subject to the page
      const subjectDiv = document.createElement("div");
      subjectDiv.className = "subject-item";
      subjectDiv.setAttribute("data-id", subject.id);
      subjectDiv.innerHTML = `<h3>${subject.name}</h3>`;
      subjectsList.appendChild(subjectDiv);

      dialog.close();
      form.reset();
    } else {
      const error = await response.text();
      console.log(`Error: ${error}`);
    }
  } catch (error) {
    console.log(`Network error: ${error.message}`);
  }
});

export { dialog, showBtn, cancelBtn, form, subjectsList };