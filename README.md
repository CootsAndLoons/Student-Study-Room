# Study Buddy

A study tracker for Fontys students. You sign in with your Canvas access token, pick a subject and start a timer, and you study in a shared room per course where you can see who else is studying at the same time. Your study time ends up in personal insights and on a weekly leaderboard.

This was our first-semester group project at Fontys ICT (September 2025 to January 2026).

| | |
|---|---|
| ![Landing page](docs/screenshots/landing.jpg) | ![Study room with the timer running](docs/screenshots/study-room.jpg) |
| ![Insights for the last 30 days](docs/screenshots/insights.jpg) | ![Weekly leaderboard](docs/screenshots/leaderboard.jpg) |

*The screenshots use demo accounts and made-up study data.*

## Features

- Sign up with your Canvas access token; your courses are pulled from Fontys Canvas
- Subjects with their own timer
- A study room per course: everyone in it sees who is studying and for how long, live over WebSockets
- Today's stats per subject: total time, longest streak, first start and last end
- Insights per day, week, month or year, with a breakdown per subject
- Weekly leaderboard
- Settings: change your name, email, password and profile picture, or delete your account

## Tech stack

- Go 1.25 with the standard `net/http` router and HTML templates
- SQLite with `sqlx`
- WebSockets (`coder/websocket`) for the live study rooms
- Plain JavaScript and CSS on the frontend
- Passwords hashed with bcrypt, Canvas tokens encrypted with AES-GCM, sessions in cookies (`gorilla/sessions`)

## Running it locally

Requires Go 1.25 or newer.

1. Create a `.env` file in the project root:
   ```
   SESSION_KEY=any-long-random-string
   API_KEY=exactly-32-characters-long-key!!
   ```
   `API_KEY` is used to encrypt the Canvas tokens and has to be 16, 24 or 32 characters long.
2. Start the server:
   ```bash
   go run .
   ```
   Or use [air](https://github.com/air-verse/air) for live reload while developing.
3. Open `http://localhost:8000` and sign up. You need a Canvas access token, which you can make in Canvas under Account → Settings → New access token.

The database (`database/maindb.db`) is created on the first start.

## Team

Made by Farouk Tatanaki, Frank Angelov Toshev, Diana Tănase and Ivan Staykov.

My part was mostly the backend: authentication, the Canvas course integration and encrypting the Canvas tokens, subjects, the study timer and the live study rooms, the daily stats (total time, longest streak, first start and last end), and connecting the settings page to the backend, including profile pictures.
