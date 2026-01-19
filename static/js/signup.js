      // Navigation Logic
      document.getElementById('nextBtn').addEventListener('click', function() {
        const email = document.getElementById('email');
        const password = document.getElementById('password');
        
        const passwordPortection = password.value;
        let msg = "";
        if (passwordPortection.length < 6) {
          msg = "Password must be at least 6 characters long.";
        } else if (!/[A-Z]/.test(passwordPortection)) {
          msg = "Password must contain at least one capital letter.";
        } else if (!/\d/.test(passwordPortection)) {
          msg = "Password must contain at least one number.";
        }
        password.setCustomValidity(msg);

        if (email.checkValidity() && password.checkValidity() && email.value && password.value) {
           document.getElementById('step-1').style.display = 'none';
           document.getElementById('step-2').style.display = 'block';
        } else {
           // Trigger browser validation UI
           document.getElementById('signupForm').reportValidity();
        }
      });



