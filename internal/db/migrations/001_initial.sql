CREATE TABLE users (
 id INTEGER PRIMARY KEY, username TEXT NOT NULL UNIQUE COLLATE NOCASE,
 name TEXT NOT NULL, password_hash TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1))
);
CREATE TABLE sessions (
 token_hash TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id),
 expires_at INTEGER NOT NULL, created_at INTEGER NOT NULL
);
CREATE INDEX sessions_expiry ON sessions(expires_at);
CREATE TABLE items (
 id INTEGER PRIMARY KEY, name TEXT NOT NULL, category TEXT NOT NULL, unit TEXT NOT NULL,
 balance_milli INTEGER NOT NULL DEFAULT 0 CHECK(balance_milli >= 0 AND balance_milli <= 9000000000000000),
 UNIQUE(name,category,unit)
);
CREATE TABLE volunteers (
 id INTEGER PRIMARY KEY, name TEXT NOT NULL, contact TEXT NOT NULL DEFAULT '',
 availability TEXT NOT NULL DEFAULT '', status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','inactive'))
);
CREATE TABLE campaigns (
 id INTEGER PRIMARY KEY, title TEXT NOT NULL, description TEXT NOT NULL,
 start_date TEXT NOT NULL, end_date TEXT NOT NULL CHECK(end_date >= start_date),
 location TEXT NOT NULL, contact TEXT NOT NULL, needed_items TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','published','closed'))
);
CREATE TABLE movements (
 id INTEGER PRIMARY KEY, type TEXT NOT NULL CHECK(type IN ('entry','exit')),
 item_id INTEGER NOT NULL REFERENCES items(id), quantity_milli INTEGER NOT NULL CHECK(quantity_milli > 0),
 date TEXT NOT NULL, donor TEXT NOT NULL DEFAULT '', notes TEXT NOT NULL DEFAULT '', purpose TEXT NOT NULL DEFAULT '',
 campaign_id INTEGER REFERENCES campaigns(id), responsible_id INTEGER NOT NULL REFERENCES users(id),
 responsible_name TEXT NOT NULL, created_at TEXT NOT NULL,
 CHECK(type != 'exit' OR length(trim(purpose)) > 0 OR campaign_id IS NOT NULL)
);
CREATE INDEX movements_date ON movements(date DESC,id DESC);
CREATE INDEX movements_item ON movements(item_id,date);
CREATE INDEX campaigns_status ON campaigns(status);
CREATE TRIGGER movements_no_update BEFORE UPDATE ON movements BEGIN SELECT RAISE(ABORT,'movements are immutable'); END;
CREATE TRIGGER movements_no_delete BEFORE DELETE ON movements BEGIN SELECT RAISE(ABORT,'movements are immutable'); END;
