package auth

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/migrate"
	"github.com/cogikyo/hgmx/pg"
)

// Schema registers auth's tables; pass it to migrate.Run before site schemas.
var Schema = migrate.Schema{Name: "auth", Models: []any{
	// Parse userTable's has-many foreign keys before migrating child tables.
	&userTable{}, &passkey{}, &code{}, &ceremony{}, &sessionTable{}, &identityTable{}, &flow{}, &nativeFlow{}, &grantTable{},
}}

type userTable struct {
	ID         pg.ID
	Email      *string         `gorm:"unique"`
	Handle     []byte          `gorm:"not null;unique"`
	Created    time.Time       `gorm:"not null"`
	Username   *string         `gorm:"uniqueIndex:auth_users_username,expression:lower(username COLLATE \"C\")"`
	Passkeys   []passkey       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Ceremonies []ceremony      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Sessions   []sessionTable  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Identities []identityTable `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Grants     []grantTable    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

func (userTable) TableName() string { return "auth_users" }

type sessionTable struct {
	ID        pg.ID
	UserID    pg.ID     `gorm:"not null;index:auth_sessions_user;index:auth_sessions_user_origin,priority:1"`
	TokenHash []byte    `gorm:"not null;unique"`
	Created   time.Time `gorm:"not null"`
	Seen      time.Time `gorm:"not null"`
	Expires   time.Time `gorm:"not null"`
	Origin    *string   `gorm:"index:auth_sessions_user_origin,priority:2"`
	ClientID  *string
	Label     *string
	Paired    *string
}

func (sessionTable) TableName() string { return "auth_sessions" }

func (s sessionTable) label() string {
	switch {
	case s.Paired != nil:
		return "Paired · " + *s.Paired
	case s.Label != nil:
		return *s.Label
	}
	return ""
}

type identityTable struct {
	UserID  pg.ID     `gorm:"not null;index:auth_identities_user"`
	Kind    string    `gorm:"primaryKey"`
	Subject string    `gorm:"primaryKey"`
	Created time.Time `gorm:"not null"`
}

func (identityTable) TableName() string { return "auth_identities" }

// Track is auth's legacy migration history.
//
// Deprecated: Use [Schema] with migrate.Run; Track is removed in v0.10.0.
var Track = migrate.Track{Name: "auth", Steps: []migrate.Step{
	{Version: 1, Name: "accounts", Up: accountsUp, Down: accountsDown},
	{Version: 2, Name: "usernames", Up: usernamesUp, Down: usernamesDown},
	{Version: 3, Name: "identities", Up: identitiesUp, Down: identitiesDown},
	{Version: 4, Name: "hosts", Up: hostsUp, Down: hostsDown},
	{Version: 5, Name: "apps", Up: appsUp, Down: appsDown},
	{Version: 6, Name: "pairing", Up: pairingUp, Down: pairingDown},
	{Version: 7, Name: "shared passkeys", Up: sharedUp},
	{Version: 8, Name: "timed pairing", Up: timedUp, Down: timedDown},
}}

func accountsUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
CREATE TABLE auth_users (
	id uuid PRIMARY KEY,
	email text NOT NULL UNIQUE,
	handle bytea NOT NULL UNIQUE,
	created timestamptz NOT NULL
);

CREATE TABLE auth_passkeys (
	id bytea PRIMARY KEY,
	user_id uuid NOT NULL REFERENCES auth_users ON DELETE CASCADE,
	name text NOT NULL,
	credential jsonb NOT NULL,
	created timestamptz NOT NULL,
	used timestamptz
);
CREATE INDEX auth_passkeys_user ON auth_passkeys (user_id);

CREATE TABLE auth_codes (
	id uuid PRIMARY KEY,
	email text NOT NULL,
	purpose text NOT NULL CHECK (purpose IN ('signin', 'link')),
	mac bytea NOT NULL,
	attempts integer NOT NULL DEFAULT 0,
	created timestamptz NOT NULL,
	expires timestamptz NOT NULL,
	consumed timestamptz
);
CREATE INDEX auth_codes_email ON auth_codes (email, created);
CREATE INDEX auth_codes_created ON auth_codes (created);

CREATE TABLE auth_ceremonies (
	id bytea PRIMARY KEY,
	kind text NOT NULL CHECK (kind IN ('login', 'register')),
	session jsonb NOT NULL,
	user_id uuid REFERENCES auth_users ON DELETE CASCADE,
	library text NOT NULL,
	expires timestamptz NOT NULL
);

CREATE TABLE auth_sessions (
	id uuid PRIMARY KEY,
	user_id uuid NOT NULL REFERENCES auth_users ON DELETE CASCADE,
	token_hash bytea NOT NULL UNIQUE,
	created timestamptz NOT NULL,
	seen timestamptz NOT NULL,
	expires timestamptz NOT NULL
);
CREATE INDEX auth_sessions_user ON auth_sessions (user_id);
`).Error
}

func accountsDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
DROP TABLE auth_sessions;
DROP TABLE auth_ceremonies;
DROP TABLE auth_codes;
DROP TABLE auth_passkeys;
DROP TABLE auth_users;
`).Error
}

func usernamesUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
ALTER TABLE auth_users ALTER COLUMN email DROP NOT NULL, ADD COLUMN username text;
CREATE UNIQUE INDEX auth_users_username ON auth_users (lower(username COLLATE "C"));

ALTER TABLE auth_codes
	ADD COLUMN session_id uuid,
	DROP CONSTRAINT auth_codes_purpose_check,
	ADD CONSTRAINT auth_codes_purpose_check CHECK (purpose IN ('signin', 'link', 'verify'));
`).Error
}

func usernamesDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
DELETE FROM auth_codes WHERE purpose = 'verify';
ALTER TABLE auth_codes
	DROP COLUMN session_id,
	DROP CONSTRAINT auth_codes_purpose_check,
	ADD CONSTRAINT auth_codes_purpose_check CHECK (purpose IN ('signin', 'link'));
ALTER TABLE auth_users DROP COLUMN username, ALTER COLUMN email SET NOT NULL;
`).Error
}

func identitiesUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
CREATE TABLE auth_identities (
	user_id uuid NOT NULL REFERENCES auth_users ON DELETE CASCADE,
	kind text NOT NULL,
	subject text NOT NULL,
	created timestamptz NOT NULL,
	PRIMARY KEY (kind, subject)
);
CREATE INDEX auth_identities_user ON auth_identities (user_id);

CREATE TABLE auth_flows (
	id bytea PRIMARY KEY,
	provider text NOT NULL,
	intent text NOT NULL CHECK (intent IN ('signin', 'link')),
	verifier text NOT NULL,
	nonce text NOT NULL,
	session_id uuid,
	next text NOT NULL,
	expires timestamptz NOT NULL
);

ALTER TABLE auth_codes ADD COLUMN user_id uuid;
CREATE INDEX auth_codes_user ON auth_codes (user_id);
`).Error
}

func identitiesDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
ALTER TABLE auth_codes DROP COLUMN user_id;
DROP TABLE auth_flows;
DROP TABLE auth_identities;
`).Error
}

func hostsUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
ALTER TABLE auth_sessions ADD COLUMN origin text;
ALTER TABLE auth_codes ADD COLUMN origin text;
ALTER TABLE auth_flows ADD COLUMN origin text;
CREATE INDEX auth_sessions_user_origin ON auth_sessions (user_id, origin);
`).Error
}

func hostsDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
DROP INDEX auth_sessions_user_origin;
ALTER TABLE auth_flows DROP COLUMN origin;
ALTER TABLE auth_codes DROP COLUMN origin;
ALTER TABLE auth_sessions DROP COLUMN origin;
`).Error
}

func appsUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
ALTER TABLE auth_sessions ADD COLUMN client_id text, ADD COLUMN label text;
ALTER TABLE auth_ceremonies
	ADD COLUMN client_id text,
	ADD COLUMN origin text,
	ADD COLUMN session_id uuid,
	ADD CONSTRAINT auth_ceremonies_native_scope
		CHECK ((client_id IS NULL AND origin IS NULL AND session_id IS NULL)
			OR (client_id IS NOT NULL AND origin IS NOT NULL
				AND ((kind = 'login' AND session_id IS NULL)
					OR (kind = 'register' AND session_id IS NOT NULL))));

CREATE TABLE auth_native_flows (
	id bytea PRIMARY KEY,
	provider text NOT NULL,
	intent text NOT NULL CHECK (intent IN ('signin', 'link')),
	nonce text NOT NULL,
	client_id text NOT NULL,
	origin text NOT NULL,
	session_id uuid,
	expires timestamptz NOT NULL,
	CHECK ((intent = 'signin' AND session_id IS NULL)
		OR (intent = 'link' AND session_id IS NOT NULL))
);
`).Error
}

func appsDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
DROP TABLE auth_native_flows;
DELETE FROM auth_ceremonies WHERE client_id IS NOT NULL;
DELETE FROM auth_sessions WHERE client_id IS NOT NULL;
ALTER TABLE auth_ceremonies
	DROP CONSTRAINT auth_ceremonies_native_scope,
	DROP COLUMN session_id,
	DROP COLUMN origin,
	DROP COLUMN client_id;
ALTER TABLE auth_sessions DROP COLUMN label, DROP COLUMN client_id;
`).Error
}

func pairingUp(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
CREATE TABLE auth_grants (
	id uuid PRIMARY KEY,
	origin text NOT NULL,
	secret_hash bytea NOT NULL UNIQUE,
	code text NOT NULL,
	decoys jsonb NOT NULL,
	device text NOT NULL,
	ip text NOT NULL,
	created timestamptz NOT NULL,
	expires timestamptz NOT NULL,
	user_id uuid REFERENCES auth_users ON DELETE CASCADE
);

ALTER TABLE auth_sessions ADD COLUMN paired text;
`).Error
}

func pairingDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
DELETE FROM auth_sessions WHERE paired IS NOT NULL;
ALTER TABLE auth_sessions DROP COLUMN paired;
DROP TABLE auth_grants;
`).Error
}

func sharedUp(_ context.Context, db *gorm.DB) error {
	return db.Exec("ALTER TABLE auth_passkeys ADD COLUMN shared_handle bytea").Error
}

func timedUp(_ context.Context, db *gorm.DB) error {
	return db.Exec("ALTER TABLE auth_grants ADD COLUMN session_life bigint").Error
}

func timedDown(_ context.Context, db *gorm.DB) error {
	return db.Exec(`
LOCK TABLE auth_grants IN ACCESS EXCLUSIVE MODE;
DELETE FROM auth_grants WHERE session_life IS NOT NULL;
DELETE FROM auth_sessions WHERE paired IS NOT NULL AND expires < created + interval '720 hours';
ALTER TABLE auth_grants DROP COLUMN session_life;
`).Error
}

// sweep runs outside address locks; SKIP LOCKED avoids waiting on active rows.
func sweep(db *gorm.DB, library string) error {
	now := time.Now()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		// Keep even consumed codes for 25 hours: rate accounting counts sign-in codes per address and email changes per account.
		{"DELETE FROM auth_codes WHERE id IN (SELECT id FROM auth_codes WHERE created < ? FOR UPDATE SKIP LOCKED)", []any{now.Add(-retention)}},
		{"DELETE FROM auth_ceremonies WHERE id IN (SELECT id FROM auth_ceremonies WHERE expires <= ? OR library <> ? FOR UPDATE SKIP LOCKED)", []any{now, library}},
		{"DELETE FROM auth_flows WHERE id IN (SELECT id FROM auth_flows WHERE expires <= ? FOR UPDATE SKIP LOCKED)", []any{now}},
		{"DELETE FROM auth_native_flows WHERE id IN (SELECT id FROM auth_native_flows WHERE expires <= ? FOR UPDATE SKIP LOCKED)", []any{now}},
		{"DELETE FROM auth_grants WHERE id IN (SELECT id FROM auth_grants WHERE expires <= ? FOR UPDATE SKIP LOCKED)", []any{now}},
	} {
		if err := db.Exec(q.sql, q.args...).Error; err != nil {
			return err
		}
	}
	return nil
}

func (a *Auth) sweep(db *gorm.DB) error {
	if err := sweep(db, a.library); err != nil {
		return err
	}
	return a.sessionTx(db, func(tx *gorm.DB, ended *endings) error {
		return ended.remove(tx, "id IN (SELECT id FROM auth_sessions WHERE NOT (?) FOR UPDATE SKIP LOCKED)", a.alive(time.Now()))
	})
}
