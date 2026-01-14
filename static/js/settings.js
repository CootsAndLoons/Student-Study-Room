      function openPicModal() {
        document.getElementById('picModal').classList.add('show');
      }

      function closePicModal(event) {
        if (!event || event.target.id === 'picModal') {
          document.getElementById('picModal').classList.remove('show');
        }
      }

      function selectProfilePic(imageSrc) {
        document.getElementById('currentProfilePicImg').src = imageSrc;
        closePicModal();
        console.log(`Profile picture changed to ${imageSrc}`);
      }

      // Username Modal Functions
      function openUsernameModal() {
        const currentUsername = document.getElementById('usernameValue').textContent;
        document.getElementById('usernameInput').value = currentUsername;
        document.getElementById('usernameModal').classList.add('show');
      }

      function closeUsernameModal(event) {
        if (!event || event.target.id === 'usernameModal') {
          document.getElementById('usernameModal').classList.remove('show');
        }
      }

      function saveUsername() {
        const newUsername = document.getElementById('usernameInput').value.trim();
        if (newUsername) {
          document.getElementById('usernameValue').textContent = newUsername;
          closeUsernameModal();
          console.log(`Username changed to: ${newUsername}`);
          // In a real app: send update to backend
        } else {
          alert('Username cannot be empty');
        }
      }

      // Email Modal Functions
      function openEmailModal() {
        const currentEmail = document.getElementById('emailValue').textContent;
        document.getElementById('emailInput').value = currentEmail;
        document.getElementById('emailModal').classList.add('show');
      }

      function closeEmailModal(event) {
        if (!event || event.target.id === 'emailModal') {
          document.getElementById('emailModal').classList.remove('show');
        }
      }

      function saveEmail() {
        const newEmail = document.getElementById('emailInput').value.trim();
        if (newEmail && newEmail.includes('@')) {
          document.getElementById('emailValue').textContent = newEmail;
          closeEmailModal();
          console.log(`Email changed to: ${newEmail}`);
          // In a real app: send update to backend
        } else {
          alert('Please enter a valid email address');
        }
      }

      // Password Modal Functions
      function openPasswordModal() {
        document.getElementById('oldPasswordInput').value = '';
        document.getElementById('passwordInput').value = '';
        document.getElementById('confirmPasswordInput').value = '';
        document.getElementById('passwordModal').classList.add('show');
      }

      function closePasswordModal(event) {
        if (!event || event.target.id === 'passwordModal') {
          document.getElementById('passwordModal').classList.remove('show');
        }
      }

      function savePassword() {
        const oldPassword = document.getElementById('oldPasswordInput').value;
        const newPassword = document.getElementById('passwordInput').value;
        const confirmPassword = document.getElementById('confirmPasswordInput').value;
        
        if (!oldPassword) {
          alert('Please enter your old password');
          return;
        }
        
        if (!newPassword) {
          alert('New password cannot be empty');
          return;
        }
        
        if (newPassword !== confirmPassword) {
          alert('Passwords do not match');
          return;
        }
        
        closePasswordModal();
        console.log('Password changed successfully');
        alert('Password changed successfully');
        // In a real app: send old and new password to backend for verification and update
      }

      function signOut() {
        if (confirm('Are you sure you want to sign out?')) {
          alert('You would be signed out\n(Frontend only - not connected to backend)');
          // In a real app: window.location.href = '/logout';
        }
      }

      function deleteAccount() {
        const confirmation = prompt('This action cannot be undone!\nType "DELETE" to confirm:');
        if (confirmation === 'DELETE') {
          alert('Account would be deleted\n(Frontend only - not connected to backend)');
          // In a real app: send delete request to backend
        }
      }


