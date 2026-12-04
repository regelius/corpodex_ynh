package store

import (
	"testing"
	"time"
)

func TestReminderTime(t *testing.T) {
	zone, e := time.LoadLocation("Europe/Paris")
	if e != nil {
		t.Fatal(e)
	}
	d, r, ok := reminderDue("2026-07-01", "", "60", zone)
	if !ok || d.Format(time.RFC3339) != "2026-07-01T07:00:00Z" || r.Format(time.RFC3339) != "2026-07-01T06:00:00Z" {
		t.Fatal(d, r, ok)
	}
	if _, _, ok := reminderDue("2026-01-01", "00:00", "-1", zone); ok {
		t.Fatal("negative lead")
	}
}
func TestPersistentReminder(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	p, _ := s.Prefs()
	p["timezone"] = "UTC"
	if _, e = s.SavePrefs(p); e != nil {
		t.Fatal(e)
	}
	o, e := s.Save("tasks", "", Obj{"title": "A", "type": "Relance", "status": "À faire", "date": "2026-01-01", "time": "12:00", "reminder": "60"})
	if e != nil {
		t.Fatal(e)
	}
	now, _ := time.Parse(time.RFC3339, "2026-01-01T11:00:00Z")
	if changed, e := s.ReminderTick(now); !changed || e != nil {
		t.Fatal(changed, e)
	}
	if changed, e := s.ReminderTick(now); changed || e != nil {
		t.Fatal(changed, e)
	}
	n, e := s.Reminders()
	if e != nil || len(n) != 1 {
		t.Fatal(n, e)
	}
	id := Text(n[0], "id")
	if e = s.ReminderAction(id, "snooze", 30, now); e != nil {
		t.Fatal(e)
	}
	if changed, e := s.ReminderTick(now.Add(29 * time.Minute)); changed || e != nil {
		t.Fatal(changed, e)
	}
	if changed, e := s.ReminderTick(now.Add(30 * time.Minute)); !changed || e != nil {
		t.Fatal(changed, e)
	}
	n, _ = s.Reminders()
	if Text(n[0], "snoozeUntil") != "" || Text(n[0], "readAt") != "" {
		t.Fatal(n)
	}
	task, _ := s.Get("tasks", Text(o, "id"))
	if Text(task, "status") != "À faire" || Text(task, "date") != "2026-01-01" {
		t.Fatal(task)
	}
	if _, e = s.Save("tasks", Text(o, "id"), Obj{"rev": Rev(task), "status": "Terminée"}); e != nil {
		t.Fatal(e)
	}
	if changed, e := s.ReminderTick(now.Add(time.Hour)); !changed || e != nil {
		t.Fatal(changed, e)
	}
	n, _ = s.Reminders()
	if n[0]["obsolete"] != true {
		t.Fatal(n)
	}
}
