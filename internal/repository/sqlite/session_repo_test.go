package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/db"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/auth"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/repository/sqlite"
	"01.tomorrow-school.ai/git/amadiuly/forum/utils"
	"github.com/google/uuid"
)

func sessionDB(t *testing.T) *db.ConnDB {
	t.Helper()
	conn, err := db.NewConnDB(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := utils.RunMigrator(conn.GetDB(), "../../../migrations"); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestCreateUserWithSessionReturnsCommitError(t *testing.T) {
	conn := sessionDB(t)
	// Force a deferred foreign key failure: INSERT succeeds, COMMIT must fail.
	_, err := conn.GetDB().Exec(`
 CREATE TABLE deferred_check (user_id TEXT REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED);
 CREATE TRIGGER reject_session AFTER INSERT ON sessions BEGIN
  INSERT INTO deferred_check (user_id) VALUES ('missing-user');
 END;`)
	if err != nil {
		t.Fatal(err)
	}
	sessions, users := sqlite.NewSessionRepo(conn), sqlite.NewUserRepo(conn)
	input := &user.User{Username: "alice", Email: "alice@example.com", PasswordHash: "test-hash"}
	session, err := sessions.CreateUserWithSession(context.Background(), time.Hour, input, users)
	if err == nil || session.ID != uuid.Nil {
		t.Fatalf("commit failure hidden: session=%+v error=%v", session, err)
	}
	var count int
	if err := conn.GetDB().QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("transaction not rolled back: count=%d error=%v", count, err)
	}
}

func TestDeleteExpiredSessions(t *testing.T) {
	conn := sessionDB(t)
	users, sessions := sqlite.NewUserRepo(conn), sqlite.NewSessionRepo(conn)
	input := &user.User{Username: "alice", Email: "alice@example.com", PasswordHash: "test-hash"}
	created, err := users.Create(context.Background(), input, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, tc := range []struct{ seen, expires time.Time }{
		{now, now.Add(time.Hour)},
		{now, now.Add(-time.Hour)},
		{now.Add(-25 * time.Hour), now.Add(time.Hour)},
	} {
		session := &auth.Session{UserID: created.ID, LastSeenAt: tc.seen, ExpiresAt: tc.expires}
		if err := sessions.Create(context.Background(), session, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := sessions.DeleteExpiredSessions(context.Background(), now, now.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := conn.GetDB().QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("expired or idle sessions survived: count=%d err=%v", count, err)
	}
}
