package store

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

const mailSchema = `CREATE TABLE IF NOT EXISTS reminder_mail(notice TEXT PRIMARY KEY REFERENCES reminder_notices(id) ON DELETE CASCADE,state TEXT NOT NULL CHECK(state IN ('sending','sent','uncertain')),at TEXT NOT NULL)`

// Validate settings on the server, including when restoring a portable archive.
func validateNoticePrefs(o Obj) error {
	for _, k := range []string{"mailEnabled", "quietEnabled", "browserNotices"} {
		if v, ok := o[k]; ok {
			if _, ok := v.(bool); !ok {
				return errors.New("préférence de notification invalide")
			}
		}
	}
	for _, k := range []string{"quietStart", "quietEnd"} {
		if v, ok := o[k]; ok {
			clock, ok := v.(string)
			if !ok {
				return errors.New("heure de tranquillité invalide")
			}
			if clock != "" {
				if _, e := time.Parse("15:04", clock); e != nil {
					return errors.New("heure de tranquillité invalide")
				}
			}
		}
	}
	if o["quietEnabled"] == true && (Text(o, "quietStart") == "" || Text(o, "quietEnd") == "" || Text(o, "quietStart") == Text(o, "quietEnd")) {
		return errors.New("plage de tranquillité invalide")
	}
	if v, ok := o["mailAddress"]; ok {
		a, ok := v.(string)
		if !ok || (a != "" && !ValidMailAddress(a)) {
			return errors.New("adresse de notification invalide")
		}
	}
	if o["mailEnabled"] == true && !ValidMailAddress(Text(o, "mailAddress")) {
		return errors.New("adresse de notification requise")
	}
	return nil
}

// A single ASCII mailbox; never accept display names, multiple recipients,
// header continuations or non-printing characters.
func ValidMailAddress(a string) bool {
	if len(a) == 0 || len(a) > 254 || strings.TrimSpace(a) != a {
		return false
	}
	for _, c := range a {
		if c < 33 || c > 126 {
			return false
		}
	}
	if strings.ContainsAny(a, ",;<>\"\\") {
		return false
	}
	v, e := mail.ParseAddress(a)
	return e == nil && v.Name == "" && v.Address == a && strings.Contains(a, "@")
}

func QuietAt(p Obj, now time.Time) bool {
	if p["quietEnabled"] != true {
		return false
	}
	zone := time.Local
	if z := Text(p, "timezone"); z != "" {
		if loc, e := time.LoadLocation(z); e == nil {
			zone = loc
		} else {
			return true
		}
	}
	clock := now.In(zone).Format("15:04")
	start, end := Text(p, "quietStart"), Text(p, "quietEnd")
	if start == "" || end == "" || start == end {
		return true
	}
	if start < end {
		return clock >= start && clock < end
	}
	return clock >= start || clock < end
}

type MailClaim struct{ Notice, Address string }

// A claim is durable before invoking the mail transport. A crash or uncertain
// transport result is NOT blindly retried, to avoid duplicate external mail.
// Notice delivery is distinct from reading or snoozing an internal reminder.
func (s *Store) ClaimReminderMail(now time.Time) (MailClaim, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return MailClaim{}, e
	}
	defer tx.Rollback()
	var raw, cutoff string
	if e = tx.QueryRow("SELECT body FROM prefs WHERE id=1").Scan(&raw); e != nil {
		return MailClaim{}, e
	}
	p, e := decodeObj(raw)
	if e != nil {
		return MailClaim{}, e
	}
	if p["mailEnabled"] != true || !ValidMailAddress(Text(p, "mailAddress")) || QuietAt(p, now) {
		return MailClaim{}, nil
	}
	if e = tx.QueryRow("SELECT COALESCE((SELECT value FROM meta WHERE key='mail_activation'),'')").Scan(&cutoff); e != nil {
		return MailClaim{}, e
	}
	if cutoff == "" {
		return MailClaim{}, nil
	}
	var id string
	if e = tx.QueryRow(`SELECT COALESCE((SELECT n.id FROM reminder_notices n WHERE n.obsolete=0 AND n.read_at='' AND n.snooze_until='' AND julianday(n.deliver)>julianday(?) AND julianday(n.created)>julianday(?) AND NOT EXISTS(SELECT 1 FROM reminder_mail m WHERE m.notice=n.id) ORDER BY n.deliver,n.id LIMIT 1),'')`, cutoff, cutoff).Scan(&id); e != nil {
		return MailClaim{}, e
	}
	if id == "" {
		return MailClaim{}, nil
	}
	if _, e = tx.Exec("INSERT INTO reminder_mail VALUES(?,'sending',?)", id, now.UTC().Format(time.RFC3339)); e != nil {
		return MailClaim{}, e
	}
	if e = tx.Commit(); e != nil {
		return MailClaim{}, e
	}
	return MailClaim{Notice: id, Address: Text(p, "mailAddress")}, nil
}
func (s *Store) FinishReminderMail(id string, accepted bool, now time.Time) error {
	state := "uncertain"
	if accepted {
		state = "sent"
	}
	r, e := s.DB.Exec("UPDATE reminder_mail SET state=?,at=? WHERE notice=? AND state='sending'", state, now.UTC().Format(time.RFC3339), id)
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return errors.New("remise non réservée")
	}
	return nil
}
func (s *Store) RecoverReminderMail() error {
	_, e := s.DB.Exec("UPDATE reminder_mail SET state='uncertain' WHERE state='sending'")
	return e
}
func (s *Store) NoticeStatus(now time.Time) (Obj, error) {
	p, e := s.Prefs()
	if e != nil {
		return nil, e
	}
	out := Obj{"quiet": QuietAt(p, now), "mailEnabled": p["mailEnabled"] == true, "browserNotices": p["browserNotices"] == true}
	for _, state := range []string{"sent", "uncertain", "sending"} {
		var n int
		if e = s.DB.QueryRow("SELECT count(*) FROM reminder_mail WHERE state=?", state).Scan(&n); e != nil {
			return nil, e
		}
		out[state] = n
	}
	return out, nil
}
