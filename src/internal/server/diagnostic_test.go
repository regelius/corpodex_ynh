package server

import (
	"context"
	"corpodex/internal/store"
	"errors"
	"testing"
	"time"
)

func TestDiagnosticScheduleAndStaleResult(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		state, frequency string
		elapsed          time.Duration
		due              bool
	}{{"complete", "daily", 23 * time.Hour, false}, {"complete", "daily", 24 * time.Hour, true}, {"complete", "weekly", 6 * 24 * time.Hour, false}, {"complete", "weekly", 7 * 24 * time.Hour, true}, {"complete", "monthly", 31 * 24 * time.Hour, true}, {"running", "daily", 48 * time.Hour, false}, {"stale", "daily", time.Minute, true}, {"error", "daily", time.Second, false}} {
		if diagnosticDue(diagnosticStatus{State: x.state, Finished: now.Add(-x.elapsed)}, x.frequency, now) != x.due {
			t.Fatalf("unexpected schedule %+v", x)
		}
	}
	// The scan runs outside writeMu. A concurrent mutation changes its epoch;
	// even a report of corruption cannot alter protection or publish itself.
	s := &Server{integrityJob: diagnosticStatus{State: "running", Report: store.Obj{"sqlite": "ok"}}}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		s.completeDiagnostic(0, now, func(context.Context) (store.Obj, error) {
			close(started)
			<-release
			return store.Obj{"critical": true}, nil
		})
		close(done)
	}()
	<-started
	if !s.writeMu.TryLock() {
		t.Fatal("scanner held write lock")
	}
	s.dataEpoch.Add(1)
	s.writeMu.Unlock()
	close(release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scan did not finish")
	}
	if s.protected.Load() || s.diagnosticStatus().State != "stale" || s.diagnosticStatus().Report["sqlite"] != "ok" {
		t.Fatal("stale result applied")
	}
	// An operational scan failure is distinct from verified corruption.
	s.protected.Store(true)
	s.completeDiagnostic(1, now, func(context.Context) (store.Obj, error) { return nil, errors.New("fixture failure") })
	if !s.protected.Load() || s.diagnosticStatus().State != "error" {
		t.Fatal("failed scan changed protection")
	}
}

func TestJournalRetentionExplicitAndVersionPreserved(t *testing.T) {
	db, e := store.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.DB.Close()
	s, e := New(db, "http://127.0.0.1:18800", "")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	cutoff := now.AddDate(0, 0, -30).Format("2006-01-02")
	if _, e = db.DB.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?),(?,?,?,?)", now.AddDate(0, 0, -31).Format(time.RFC3339), "fixture-old", "", "", cutoff+"T00:00:00.1Z", "fixture-boundary", "", ""); e != nil {
		t.Fatal(e)
	}
	count := func() int {
		var n int
		if e := db.DB.QueryRow("SELECT count(*) FROM journal WHERE action LIKE 'fixture-%'").Scan(&n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	s.diagnosticTick(now)
	if count() != 2 {
		t.Fatal("default retention pruned log")
	}
	p, e := db.Prefs()
	if e != nil {
		t.Fatal(e)
	}
	p["journalRetentionDays"] = "30"
	if _, e = db.SavePrefs(p); e != nil {
		t.Fatal(e)
	}
	var versions int
	if e = db.DB.QueryRow("SELECT count(*) FROM versions").Scan(&versions); e != nil {
		t.Fatal(e)
	}
	s.diagnosticTick(now)
	if count() != 1 {
		t.Fatal("retention cutoff wrong")
	}
	var after int
	if e = db.DB.QueryRow("SELECT count(*) FROM versions").Scan(&after); e != nil || after != versions {
		t.Fatal("retention modified versions")
	}
}
