function openPicModal() {
  document.getElementById("picModal").classList.add("show");
}

function closePicModal(event) {
  if (!event || event.target.id === "picModal") {
    document.getElementById("picModal").classList.remove("show");
  }
}

async function selectProfilePic(imageSrc) {
  try {
    const imageNumber = imageSrc.match(/cat(\d)\.jpeg/)[1];

    const response = await fetch("/settings", {
      method: "PATCH",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        pfp: `static/images/cat${imageNumber}.jpeg`,
      }),
    });

    if (!response.ok) {
      alert("Failed to update profile picture");
      return;
    }

    document.getElementById("currentProfilePicImg").src = imageSrc;
    closePicModal();
  } catch (err) {
    console.error(err);
    alert("Unexpected error");
  }
  console.log(`Profile picture changed to ${imageSrc}`);
}

// Username Modal Functions
function openUsernameModal() {
  const currentUsername = document.getElementById("usernameValue").textContent;
  document.getElementById("usernameInput").value = currentUsername;
  document.getElementById("usernameModal").classList.add("show");
}

function closeUsernameModal(event) {
  if (!event || event.target.id === "usernameModal") {
    document.getElementById("usernameModal").classList.remove("show");
  }
}

async function saveUsername() {
  const newUsername = document.getElementById("usernameInput").value.trim();

  if (!newUsername) {
    alert("Username cannot be empty");
    return;
  }

  try {
    const response = await fetch("/settings", {
      method: "PATCH",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        username: newUsername,
      }),
    });

    if (!response.ok) {
      alert("Failed to update username");
      return;
    }

    document.getElementById("usernameValue").textContent = newUsername;
    closeUsernameModal();
  } catch (err) {
    console.error(err);
    alert("Unexpected error");
  }
}

// Email Modal Functions
function openEmailModal() {
  const currentEmail = document.getElementById("emailValue").textContent;
  document.getElementById("emailInput").value = currentEmail;
  document.getElementById("emailModal").classList.add("show");
}

function closeEmailModal(event) {
  if (!event || event.target.id === "emailModal") {
    document.getElementById("emailModal").classList.remove("show");
  }
}

async function saveEmail() {
  const newEmail = document.getElementById("emailInput").value.trim();
  if (newEmail && newEmail.includes("@")) {
    document.getElementById("emailValue").textContent = newEmail;
    try {
      const response = await fetch("/settings", {
        method: "PATCH",
        credentials: "same-origin",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          email: newEmail,
        }),
      });

      if (!response.ok) {
        const errorText = await response.text();

        if (response.status === 409) {
          alert(
            "This email address is already in use. Please use a different email.",
          );
        } else {
          alert("Failed to update email: " + errorText);
        }
        return;
      }
    } catch (err) {
      console.error(err);
      alert("Unexpected error");
    }

    closeEmailModal();
    window.location.href = "/";
  } else {
    alert("Please enter a valid email address");
  }
}

function openPasswordModal() {
  document.getElementById("passwordInput").value = "";
  document.getElementById("confirmPasswordInput").value = "";
  document.getElementById("passwordModal").classList.add("show");
}

function closePasswordModal(event) {
  if (!event || event.target.id === "passwordModal") {
    document.getElementById("passwordModal").classList.remove("show");
  }
}

async function savePassword() {
  const newPassword = document.getElementById("passwordInput").value;
  const confirmPassword = document.getElementById("confirmPasswordInput").value;

  if (!newPassword) {
    alert("New password cannot be empty");
    return;
  }

  if (newPassword !== confirmPassword) {
    alert("Passwords do not match");
    return;
  }

  try {
    const response = await fetch("/settings", {
      method: "PATCH",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        password: newPassword,
      }),
    });

    if (!response.ok) {
      alert("Failed to update password");
      return;
    }
  } catch (err) {
    console.error(err);
    alert("Unexpected error");
  }

  closePasswordModal();
  window.location.href = "/";
}

function signOut() {
  if (confirm("Are you sure you want to sign out?")) {
    alert(
      "You would be signed out\n(Frontend only - not connected to backend)",
    );
    // In a real app: window.location.href = '/logout';
  }
}

async function deleteAccount() {
  try {
    const response = await fetch("/settings", {
      method: "DELETE",
      credentials: "same-origin",
    });

    if (!response.ok) {
      alert("Failed to delete account");
      return;
    }

    window.location.href = "/";
  } catch (err) {
    console.error(err);
    alert("Unexpected error deleting account");
  }
}
