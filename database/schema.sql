CREATE TABLE IF NOT EXISTS "users" (
	id	INTEGER NOT NULL,
	name TEXT NOT NULL,
	email	TEXT NOT NULL,
	password	TEXT NOT NULL,
	canvas_api_key	TEXT NOT NULL,
    pfp BLOB NOT NULL,
	PRIMARY KEY("id"),
    /* add the canvas_api_key to the unique for production */
    UNIQUE(email)
);

CREATE TABLE IF NOT EXISTS courses (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    canvas_id TEXT NOT NULL,
    name TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user_id, canvas_id)
);

CREATE TABLE IF NOT EXISTS subjects (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user_id, name)
);
-- Tracks each day's overall stats per subject
CREATE TABLE IF NOT EXISTS daily_study_stats (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    subject_id INTEGER NOT NULL,
    study_date DATE NOT NULL, -- Just the date (e.g., '2024-05-05')
    total_time_seconds INTEGER DEFAULT 0, -- Cumulative time for the day
    longest_streak_seconds INTEGER DEFAULT 0, -- Longest continuous session
    first_start_time TEXT, -- HH:MM format when they first started
    last_end_time TEXT, -- HH:MM format when they last paused (or NULL if active)
    session_count INTEGER DEFAULT 0, -- Number of times they started a session
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE,
    UNIQUE(user_id, subject_id, study_date)
);
-- Tracks individual study streaks/sessions
CREATE TABLE IF NOT EXISTS study_sessions (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    subject_id INTEGER NOT NULL,
    start_time TEXT NOT NULL, -- ISO 8601 timestamp
    end_time TEXT, -- ISO 8601 timestamp (NULL if currently active)
    duration_seconds INTEGER DEFAULT 0,
    study_date DATE NOT NULL, -- Which day this session belongs to
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_daily_stats_lookup ON daily_study_stats(user_id, subject_id, study_date);
CREATE INDEX IF NOT EXISTS idx_sessions_lookup ON study_sessions(user_id, subject_id, study_date);
CREATE INDEX IF NOT EXISTS idx_active_sessions ON study_sessions(user_id, subject_id, end_time) WHERE end_time IS NULL;
