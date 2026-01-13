      // Navigation Logic
      document.getElementById('nextBtn').addEventListener('click', function() {
        const email = document.getElementById('email');
        const password = document.getElementById('password');
        
        if (email.checkValidity() && password.checkValidity() && email.value && password.value) {
           document.getElementById('step-1').style.display = 'none';
           document.getElementById('step-2').style.display = 'block';
        } else {
           // Trigger browser validation UI
           document.getElementById('signupForm').reportValidity();
        }
      });

      // Submission Logic
      document.getElementById('signupForm').addEventListener('submit', async function(e) {
        e.preventDefault();
        
        const errorDiv = document.getElementById('error-message');
        const formData = new FormData(this);
        
        try {
          const response = await fetch('/signup', {
            method: 'POST',
            body: new URLSearchParams(formData),
            headers: {
              'Content-Type': 'application/x-www-form-urlencoded',
            },
            redirect: 'follow' 
          });

          if (response.ok) {
            // Assume success
             errorDiv.textContent = "Account created! Redirecting to login...";
             errorDiv.style.color = "green";
             errorDiv.style.display = 'block';
             setTimeout(() => window.location.href = "/login", 1500);
          } else {
             errorDiv.textContent = "Signup failed. Please try again.";
             errorDiv.style.display = 'block';
          }
        } catch (error) {
          console.error('Error:', error);
          errorDiv.textContent = "Network error. Please try again.";
          errorDiv.style.display = 'block';
        }
      });

export { errorDiv };