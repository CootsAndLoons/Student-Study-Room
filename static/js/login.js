    document.querySelector('form').addEventListener('submit', async function(e) {
        e.preventDefault();

        const errorDiv = document.getElementById('error-message');
        const formData = new FormData(this);

        try {
          const response = await fetch('/login', {
            method: 'POST',
            body: new URLSearchParams(formData),
            headers: {
              'Content-Type': 'application/x-www-form-urlencoded',
            },
            redirect: 'follow'
          });

          console.log(response);

          if (response.redirected) {
             // Successful login redirected us
            window.location.href = response.url;
          } else if (response.status === 401) {
            console.log("Invalid email or password.");
            errorDiv.textContent = "Invalid email or password.";
            errorDiv.style.display = 'block';
          } else if (response.ok) {
            console.log("Unexpected 200 response without redirect.");
          } else {
            // Server returned other error code
            console.log("An error occurred. Please try again.");
            errorDiv.textContent = "An error occurred. Please try again.";
            errorDiv.style.display = 'block';
          }
        } catch (error) {
          console.error('Error:', error);
          console.log("Network error. Please try again.");
          errorDiv.textContent = "Network error. Please try again.";
          errorDiv.style.display = 'block';
        }
      });
