package store

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// A reminder is generated once per task, scheduled due time and lead time.
// Acknowledging a notification never changes the task's business status.
func reminderDue(date, clock, lead string, zone *time.Location) (time.Time, time.Time, bool) {
	if date == "" || lead == "" {
		return time.Time{}, time.Time{}, false
	}
	n, e := strconv.Atoi(lead)
	if e != nil || n < 0 || n > 525600 {
		return time.Time{}, time.Time{}, false
	}
	if clock == "" {
		clock = "09:00"
	}
	due, e := time.ParseInLocation("2006-01-02 15:04", date+" "+clock, zone)
	if e != nil {
		return time.Time{}, time.Time{}, false
	}
	return due.UTC(), due.Add(-time.Duration(n) * time.Minute).UTC(), true
}
func (s *Store) ReminderTick(now time.Time) (bool, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	var body string
	if e = tx.QueryRow("SELECT body FROM prefs WHERE id=1").Scan(&body); e != nil {
		return false, e
	}
	prefs, e := decodeObj(body)
	if e != nil {
		return false, e
	}
	zone := time.Local
	if z := Text(prefs, "timezone"); z != "" {
		zone, e = time.LoadLocation(z)
		if e != nil {
			return false, errors.New("fuseau horaire invalide")
		}
	}
	r, e := tx.Query("SELECT t.id,t.date,t.time,t.reminder FROM tasks t JOIN entities e ON e.id=t.id WHERE e.state='active' AND t.status NOT IN ('Terminée','Annulée') AND t.date<>'' AND t.reminder<>''")
	if e != nil {
		return false, e
	}
	type task struct{ id, date, clock, lead string }
	tasks := []task{}
	for r.Next() {
		var t task
		if e = r.Scan(&t.id, &t.date, &t.clock, &t.lead); e != nil {
			r.Close()
			return false, e
		}
		tasks = append(tasks, t)
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return false, e
	}
	current := map[string]string{}
	changed := false
	for _, t := range tasks {
		due, deliver, ok := reminderDue(t.date, t.clock, t.lead, zone)
		if !ok {
			continue
		}
		key := due.Format(time.RFC3339) + "/" + deliver.Format(time.RFC3339)
		current[t.id] = key
		if now.Before(deliver) {
			continue
		}
		res, e := tx.Exec("INSERT INTO reminder_notices(id,task,schedule,due,deliver,created,read_at,snooze_until,obsolete) VALUES(?,?,?,?,?,?,'','',0) ON CONFLICT(task,schedule) DO UPDATE SET obsolete=0,read_at='',snooze_until='' WHERE reminder_notices.obsolete=1", UUID(), t.id, key, due.Format(time.RFC3339), deliver.Format(time.RFC3339), now.UTC().Format(time.RFC3339))
		if e != nil {
			return false, e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return false, e
		}
		changed = changed || n > 0
	}
	r, e = tx.Query("SELECT id,task,schedule,snooze_until FROM reminder_notices WHERE obsolete=0")
	if e != nil {
		return false, e
	}
	type notice struct{ id, task, key, snooze string }
	notices := []notice{}
	for r.Next() {
		var n notice
		if e = r.Scan(&n.id, &n.task, &n.key, &n.snooze); e != nil {
			r.Close()
			return false, e
		}
		notices = append(notices, n)
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return false, e
	}
	for _, n := range notices {
		if current[n.task] != n.key {
			if _, e = tx.Exec("UPDATE reminder_notices SET obsolete=1 WHERE id=?", n.id); e != nil {
				return false, e
			}
			changed = true
			continue
		}
		if n.snooze != "" {
			until, e := time.Parse(time.RFC3339, n.snooze)
			if e != nil {
				return false, e
			}
			if !now.Before(until) {
				if _, e = tx.Exec("UPDATE reminder_notices SET snooze_until='',read_at='' WHERE id=?", n.id); e != nil {
					return false, e
				}
				changed = true
			}
		}
	}
	return changed, tx.Commit()
}
func (s *Store) Reminders() ([]Obj, error)    { return s.reminders(false) }
func (s *Store) AllReminders() ([]Obj, error) { return s.reminders(true) }
func (s *Store) reminders(all bool) ([]Obj, error) {
	q := "SELECT n.id,n.task,t.title,n.schedule,n.due,n.deliver,n.created,n.read_at,n.snooze_until,n.obsolete FROM reminder_notices n JOIN tasks t ON t.id=n.task ORDER BY n.created DESC,n.id"
	if !all {
		q += " LIMIT 1000"
	}
	r, e := s.DB.Query(q)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []Obj{}
	for r.Next() {
		var id, task, title, schedule, due, deliver, created, read, snooze string
		var obsolete int
		if e = r.Scan(&id, &task, &title, &schedule, &due, &deliver, &created, &read, &snooze, &obsolete); e != nil {
			return nil, e
		}
		out = append(out, Obj{"id": id, "task": task, "title": title, "schedule": schedule, "due": due, "deliver": deliver, "created": created, "readAt": read, "snoozeUntil": snooze, "obsolete": obsolete != 0})
	}
	return out, r.Err()
}
func (s *Store) ReminderAction(id, action string, minutes int, now time.Time) error {
	if !uuidPattern.MatchString(id) {
		return ErrMissing
	}
	var q string
	args := []any{}
	switch action {
	case "read":
		q = "UPDATE reminder_notices SET read_at=? WHERE id=? AND obsolete=0"
		args = []any{now.UTC().Format(time.RFC3339), id}
	case "unread":
		q = "UPDATE reminder_notices SET read_at='' WHERE id=? AND obsolete=0"
		args = []any{id}
	case "snooze":
		if minutes < 1 || minutes > 10080 {
			return errors.New("report invalide")
		}
		q = "UPDATE reminder_notices SET snooze_until=?,read_at=? WHERE id=? AND obsolete=0"
		args = []any{now.Add(time.Duration(minutes) * time.Minute).UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339), id}
	default:
		return errors.New("action invalide")
	}
	res, e := s.DB.Exec(q, args...)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrMissing
	}
	return nil
}
func validTask(o Obj) error {
	if !choice(Text(o, "status"), "À faire", "En cours", "Terminée", "Annulée") {
		return errors.New("statut de tâche invalide")
	}
	if v := Text(o, "reminder"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 0 || n > 525600 || Text(o, "date") == "" {
			return errors.New("rappel invalide : date et minutes requises")
		}
	}
	for _, k := range []string{"time", "endTime"} {
		if v := Text(o, k); v != "" {
			if _, e := time.Parse("15:04", v); e != nil {
				return errors.New("heure invalide")
			}
		}
	}
	return nil
}
func decodeObj(body string) (Obj, error) {
	o := Obj{}
	e := json.Unmarshal([]byte(body), &o)
	return o, e
}
