package app

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"wordrec/common/crypto"
	"wordrec/common/timeutil"

	_ "modernc.org/sqlite"
)

// OpenDB opens the SQLite database, enables WAL and foreign keys, runs migrations, and seeds defaults.
func OpenDB(cfg Config) (*sql.DB, error) {
	if cfg.DBPath != ":memory:" {
		if dir := filepath.Dir(cfg.DBPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA cache_size = -64000;",
		"PRAGMA temp_store = MEMORY;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec pragma %s: %w", p, err)
		}
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	if err := seedDefaults(db, cfg); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	password TEXT NOT NULL,
	salt TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'mini-admin', 'admin')),
	is_active INTEGER NOT NULL DEFAULT 1,
	token_version INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS words (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	word TEXT NOT NULL UNIQUE,
	trans TEXT NOT NULL,
	pos TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	difficulty TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS study_records (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	uid INTEGER NOT NULL,
	range TEXT NOT NULL,
	cc INTEGER NOT NULL DEFAULT 0,
	ic INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	FOREIGN KEY (uid) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS mistake_book (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	uid INTEGER NOT NULL,
	wid INTEGER NOT NULL,
	times INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE (uid, wid),
	FOREIGN KEY (uid) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (wid) REFERENCES words(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS invite_codes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL UNIQUE,
	created_by INTEGER NOT NULL,
	used_by INTEGER,
	used_at TEXT,
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL,
	FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (used_by) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS assignments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	teacher_id INTEGER NOT NULL,
	student_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	due_date TEXT,
	created_at TEXT NOT NULL,
	FOREIGN KEY (teacher_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (student_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS assignment_words (
	assignment_id INTEGER NOT NULL,
	wid INTEGER NOT NULL,
	PRIMARY KEY (assignment_id, wid),
	FOREIGN KEY (assignment_id) REFERENCES assignments(id) ON DELETE CASCADE,
	FOREIGN KEY (wid) REFERENCES words(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS login_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	uid INTEGER,
	username TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT '',
	ip TEXT NOT NULL DEFAULT '',
	user_agent TEXT NOT NULL DEFAULT '',
	success INTEGER NOT NULL DEFAULT 0,
	reason TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS word_memory (
	uid INTEGER NOT NULL,
	wid INTEGER NOT NULL,
	reps INTEGER NOT NULL DEFAULT 0,
	interval_days REAL NOT NULL DEFAULT 0,
	ease REAL NOT NULL DEFAULT 2.5,
	lapses INTEGER NOT NULL DEFAULT 0,
	stability REAL NOT NULL DEFAULT 0.5,
	last_result INTEGER NOT NULL DEFAULT 0,
	last_review_at TEXT NOT NULL,
	next_review_at TEXT NOT NULL,
	PRIMARY KEY (uid, wid),
	FOREIGN KEY (uid) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (wid) REFERENCES words(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS auto_daily_tasks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	teacher_id INTEGER NOT NULL,
	student_id INTEGER NOT NULL,
	title_prefix TEXT NOT NULL,
	word_count INTEGER NOT NULL DEFAULT 20,
	pos TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	difficulty TEXT NOT NULL DEFAULT '',
	exclude_studied INTEGER NOT NULL DEFAULT 1,
	timezone TEXT NOT NULL DEFAULT 'Asia/Shanghai',
	is_active INTEGER NOT NULL DEFAULT 1,
	last_generated_date TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	FOREIGN KEY (teacher_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (student_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS webhook_configs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	owner_id INTEGER NOT NULL DEFAULT 0,
	name TEXT NOT NULL,
	channel TEXT NOT NULL DEFAULT 'telegram' CHECK (channel IN ('telegram', 'generic')),
	url TEXT NOT NULL DEFAULT '',
	bot_token TEXT NOT NULL DEFAULT '',
	chat_id TEXT NOT NULL DEFAULT '',
	events TEXT NOT NULL DEFAULT 'assignment_created,daily_task_generated,invite_generated',
	is_active INTEGER NOT NULL DEFAULT 1,
	token_version INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_study_records_uid ON study_records(uid);
CREATE INDEX IF NOT EXISTS idx_mistake_book_uid ON mistake_book(uid);
CREATE INDEX IF NOT EXISTS idx_words_pos ON words(pos);
CREATE INDEX IF NOT EXISTS idx_invite_codes_code ON invite_codes(code);
CREATE INDEX IF NOT EXISTS idx_assignments_student ON assignments(student_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_created ON login_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_word_memory_due ON word_memory(uid, next_review_at);
CREATE INDEX IF NOT EXISTS idx_auto_daily_tasks_student ON auto_daily_tasks(student_id, is_active);
CREATE INDEX IF NOT EXISTS idx_webhook_configs_owner ON webhook_configs(owner_id, is_active);
`
	_, err := db.Exec(schema)
	if err != nil {
		return err
	}

	// Idempotent column migrations for existing databases.
	for _, col := range []string{
		`ALTER TABLE users ADD COLUMN token_version INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE words ADD COLUMN source TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE words ADD COLUMN difficulty TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE auto_daily_tasks ADD COLUMN source TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE auto_daily_tasks ADD COLUMN difficulty TEXT NOT NULL DEFAULT ''`,
	} {
		_, _ = db.Exec(col)
	}
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_words_source ON words(source)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_words_difficulty ON words(difficulty)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_words_word_lower ON words(LOWER(word))`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_assignments_teacher_created ON assignments(teacher_id, created_at DESC)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_assignments_student_created ON assignments(student_id, created_at DESC)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_assignment_words_wid ON assignment_words(wid)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_study_records_uid_created ON study_records(uid, created_at DESC)`)
	return nil
}

func seedDefaults(db *sql.DB, cfg Config) error {
	if err := ensureUser(db, cfg.AdminUser, "系统管理员", cfg.AdminPass, "admin"); err != nil {
		return err
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(1) FROM words").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		now := timeutil.NowUTC()
		starter := [][3]string{
			{"abandon", "v. 放弃；抛弃", "v."},
			{"ability", "n. 能力；才能", "n."},
			{"accurate", "adj. 准确的；精确的", "adj."},
			{"achieve", "v. 达到；完成", "v."},
			{"adapt", "v. 适应；改编", "v."},
			{"adequate", "adj. 足够的；适当的", "adj."},
			{"advocate", "v. 提倡；拥护 n. 倡导者", "v."},
			{"affect", "v. 影响；打动", "v."},
			{"although", "conj. 虽然；尽管", "conj."},
			{"approach", "v. 接近 n. 方法", "v."},
			{"available", "adj. 可用的；有空的", "adj."},
			{"benefit", "n. 利益 v. 有益于", "n."},
			{"briefly", "adv. 简要地；短暂地", "adv."},
			{"challenge", "n. 挑战 v. 向……挑战", "n."},
			{"clearly", "adv. 清晰地；明显地", "adv."},
			{"commit", "v. 承诺；致力于", "v."},
			{"concept", "n. 概念；观念", "n."},
			{"confident", "adj. 自信的；确信的", "adj."},
			{"confirm", "v. 确认；证实", "v."},
			{"consider", "v. 考虑；认为", "v."},
			{"consistent", "adj. 一致的；持续的", "adj."},
			{"context", "n. 上下文；背景", "n."},
			{"despite", "prep. 尽管；不管", "prep."},
			{"develop", "v. 发展；开发", "v."},
		}
		stmt, err := db.Prepare("INSERT OR IGNORE INTO words(word, trans, pos, created_at) VALUES (?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, w := range starter {
			if _, err := stmt.Exec(w[0], w[1], w[2], now); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureUser(db *sql.DB, username, name, password, role string) error {
	var exists int
	if err := db.QueryRow("SELECT COUNT(1) FROM users WHERE username = ?", username).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}
	salt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}
	hash := crypto.HashPassword(password, salt)
	now := timeutil.NowUTC()
	_, err = db.Exec(
		`INSERT INTO users(username, name, password, salt, role, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
		username, name, hash, salt, role, now, now,
	)
	return err
}
