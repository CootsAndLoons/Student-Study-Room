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



