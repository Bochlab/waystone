package auth

import (
	"testing"
	"time"
)

func TestSessionLifetime(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	owner := newBrowser(t, db)
	s := owner.service
	t.Cleanup(s.WaitForRenewals)
	owner.call("POST", "/api/setup", ownerLogin, 204)
	const hour, day = int64(3600), int64(86400)
	if cookie := owner.cookies["__Host-waystone"]; int64(cookie.MaxAge) != 30*day {
		t.Fatalf("cookie lives %d seconds", cookie.MaxAge)
	}
	// Seconds left until each limit. Allow for the time the test itself takes.
	left := func() (idle, total int64) {
		t.Helper()
		s.WaitForRenewals()
		if err := db.QueryRow("SELECT expires, ends FROM sessions").Scan(&idle, &total); err != nil {
			t.Fatal(err)
		}
		now := time.Now().Unix()
		return idle - now, total - now
	}
	near := func(got, want int64) bool { return got <= want && got > want-60 }
	pass := func(seconds int64) {
		t.Helper()
		if _, err := db.Exec("UPDATE sessions SET expires=expires-$1, ends=ends-$1", seconds); err != nil {
			t.Fatal(err)
		}
	}
	if idle, total := left(); !near(idle, 7*day) || !near(total, 30*day) {
		t.Fatalf("new session: %d %d", idle, total)
	}
	pass(hour / 2)
	owner.session()
	if idle, _ := left(); !near(idle, 7*day-hour/2) {
		t.Fatalf("wrote again within the hour: %d", idle)
	}
	// Use it every six days. The idle limit moves, the total limit does not.
	pass(-hour / 2)
	for d := int64(6); d <= 24; d += 6 {
		pass(6 * day)
		if owner.session().User == nil {
			t.Fatalf("signed out on day %d despite use", d)
		}
		if idle, total := left(); !near(idle, min(7*day, 30*day-d*day)) || !near(total, 30*day-d*day) {
			t.Fatalf("day %d: %d %d", d, idle, total)
		}
	}
	pass(6*day - hour)
	if owner.session().User == nil {
		t.Fatal("signed out before day 30")
	}
	if idle, total := left(); idle != total {
		t.Fatalf("idle limit passed the total limit: %d %d", idle, total)
	}
	pass(hour)
	if owner.session().User != nil {
		t.Fatal("session outlived 30 days of daily use")
	}

	owner.call("POST", "/api/login", ownerLogin, 204)
	if owner.session().Ended {
		t.Fatal("active session reported as ended")
	}
	pass(7*day - 60)
	if owner.session().User == nil {
		t.Fatal("signed out within a week")
	}
	left()
	pass(7 * day)
	for range 2 {
		if state := owner.session(); state.User != nil || !state.Ended {
			t.Fatalf("a week without use: %+v", state)
		}
		left()
	}
	owner.call("POST", "/api/tokens", `{"name":"late"}`, 401)
	if state := owner.fresh().session(); state.Ended {
		t.Fatal("a new browser has no session that ended")
	}
}

func TestRenewalNeverRestoresAccess(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	owner := newBrowser(t, db)
	s := owner.service
	t.Cleanup(s.WaitForRenewals)
	owner.call("POST", "/api/setup", ownerLogin, 204)
	token := digest(owner.cookies["__Host-waystone"].Value)
	now := time.Now()
	renew := func() { s.used(token, now.Unix()+1, now.Add(maxLifetime).Unix(), now); s.WaitForRenewals() }
	owner.call("POST", "/api/logout", "{}", 204)
	renew()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("signed-out session came back: %d %v", count, err)
	}
	owner.call("POST", "/api/login", ownerLogin, 204)
	token = digest(owner.cookies["__Host-waystone"].Value)
	if _, err := db.Exec("UPDATE sessions SET expires=$1", now.Unix()-1); err != nil {
		t.Fatal(err)
	}
	renew()
	if owner.session().User != nil {
		t.Fatal("a late renewal restored an expired session")
	}
	// A password change ends other sessions at once. Their pages cannot know why.
	owner.call("POST", "/api/login", ownerLogin, 204)
	other := owner.fresh()
	other.call("POST", "/api/login", ownerLogin, 204)
	owner.call("PUT", "/api/password", `{"currentPassword":"waystone test pass","password":"updated password"}`, 204)
	if state := other.session(); state.User != nil || state.Ended {
		t.Fatalf("unexpected state after a password change: %+v", state)
	}
}
