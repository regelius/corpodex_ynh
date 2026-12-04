package store

import (
	"testing"
	"time"
)

func TestNoticeQuietAndAddress(t *testing.T) {
	p := Obj{"timezone": "Europe/Paris", "quietEnabled": true, "quietStart": "22:00", "quietEnd": "07:00"}
	for _, c := range []struct {
		ts    string
		quiet bool
	}{{"2026-07-01T20:00:00Z", true}, {"2026-07-02T03:00:00Z", true}, {"2026-07-02T05:00:00Z", false}, {"2026-07-01T19:59:00Z", false}} {
		now, _ := time.Parse(time.RFC3339, c.ts)
		if QuietAt(p, now) != c.quiet {
			t.Fatal(c)
		}
	}
	p["quietEnd"] = "22:00"
	if validateNoticePrefs(p) == nil {
		t.Fatal("empty interval accepted")
	}
	for _, bad := range []string{"a@b.test\r\nBcc: other@c.test", "A <a@b.test>", "a@b.test,b@c.test", "a@b.test ", ""} {
		if ValidMailAddress(bad) {
			t.Fatal("unsafe mailbox accepted")
		}
	}
	if !ValidMailAddress("owner+notice@example.test") {
		t.Fatal("valid mailbox rejected")
	}
}
func TestReminderMailClaim(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	p, _ := s.Prefs()
	p["timezone"] = "UTC"
	p["mailEnabled"] = true
	p["mailAddress"] = "owner@example.test"
	p["quietEnabled"] = true
	p["quietStart"] = "22:00"
	p["quietEnd"] = "07:00"
	if _, e = s.SavePrefs(p); e != nil {
		t.Fatal(e)
	}
	// Artificial deterministic cutoff, never a real message.
	if _, e = s.DB.Exec("UPDATE meta SET value='2026-01-01T00:00:00Z' WHERE key='mail_activation'"); e != nil {
		t.Fatal(e)
	}
	for _, date := range []string{"2025-12-31", "2026-01-02", "2026-01-03"} {
		if _, e = s.Save("tasks", "", Obj{"title": "A", "type": "Relance", "status": "À faire", "date": date, "time": "00:00", "reminder": "0"}); e != nil {
			t.Fatal(e)
		}
	}
	t1, _ := time.Parse(time.RFC3339, "2026-01-02T00:01:00Z")
	if _, e = s.ReminderTick(t1); e != nil {
		t.Fatal(e)
	}
	if c, e := s.ClaimReminderMail(t1); e != nil || c.Notice != "" {
		t.Fatal(c, e)
	}
	t2 := t1.Add(7 * time.Hour)
	c, e := s.ClaimReminderMail(t2)
	if e != nil || c.Notice == "" || c.Address != "owner@example.test" {
		t.Fatal(c, e)
	}
	if c, e := s.ClaimReminderMail(t2); e != nil || c.Notice != "" {
		t.Fatal("duplicate", c, e)
	}
	if e = s.FinishReminderMail(c.Notice, true, t2); e != nil {
		t.Fatal(e)
	}
	t3 := t2.Add(24 * time.Hour)
	if _, e = s.ReminderTick(t3); e != nil {
		t.Fatal(e)
	}
	c, e = s.ClaimReminderMail(t3)
	if e != nil || c.Notice == "" {
		t.Fatal(c, e)
	}
	if e = s.RecoverReminderMail(); e != nil {
		t.Fatal(e)
	}
	if c, e := s.ClaimReminderMail(t3); e != nil || c.Notice != "" {
		t.Fatal("uncertain resend", c, e)
	}
	st, e := s.NoticeStatus(t3)
	if e != nil || st["sent"] != 1 || st["uncertain"] != 1 {
		t.Fatal(st, e)
	}
	p, _ = s.Prefs()
	p["mailEnabled"] = false
	if _, e = s.SavePrefs(p); e != nil {
		t.Fatal(e)
	}
	if c, e := s.ClaimReminderMail(t3); e != nil || c.Notice != "" {
		t.Fatal(c, e)
	}
}
