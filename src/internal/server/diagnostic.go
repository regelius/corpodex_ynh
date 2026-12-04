package server

import (
	"context"
	"corpodex/internal/store"
	"log"
	"strconv"
	"time"
)

type diagnosticStatus struct {
	State    string    `json:"state"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
	Report   store.Obj `json:"report,omitempty"`
}

func (s *Server) diagnosticStatus() diagnosticStatus {
	s.integrityMu.Lock()
	defer s.integrityMu.Unlock()
	return s.integrityJob
}

// Caller owns writeMu when capturing the generation. SQL scanning and hashing
// run outside the write lock; a stale result can never change protection mode.
func (s *Server) startDiagnostic() bool {
	s.integrityMu.Lock()
	if s.integrityJob.State == "running" {
		s.integrityMu.Unlock()
		return false
	}
	generation := s.dataEpoch.Load()
	start := time.Now().UTC()
	s.integrityJob.State = "running"
	s.integrityJob.Started = start
	s.integrityMu.Unlock()
	go s.completeDiagnostic(generation, start, s.S.CheckIntegrityReadOnly)
	return true
}
func (s *Server) completeDiagnostic(generation uint64, start time.Time, scan func(context.Context) (store.Obj, error)) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	report, e := scan(ctx)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.integrityMu.Lock()
	defer s.integrityMu.Unlock()
	now := time.Now().UTC()
	s.integrityJob.Finished = now
	if generation != s.dataEpoch.Load() {
		s.integrityJob.State = "stale"
		return
	}
	if e != nil {
		s.integrityJob.State = "error"
		log.Print("asynchronous integrity check failed")
		return
	}
	critical, _ := report["critical"].(bool)
	s.protected.Store(critical)
	report["protected"] = critical
	s.integrityJob = diagnosticStatus{State: "complete", Started: start, Finished: now, Report: report}
	if !critical {
		s.audit("integrity_checked")
	}
	s.Notify()
}
func diagnosticDue(state diagnosticStatus, frequency string, now time.Time) bool {
	if state.State == "running" {
		return false
	}
	if state.State == "stale" || state.State == "error" {
		return now.Sub(state.Finished) >= time.Minute
	}
	d := 7 * 24 * time.Hour
	if frequency == "daily" {
		d = 24 * time.Hour
	} else if frequency == "monthly" {
		return !now.Before(state.Finished.AddDate(0, 1, 0))
	}
	return !now.Before(state.Finished.Add(d))
}

// A brief lock is used only to capture configuration/start the job; all heavy
// scanning occurs on the dedicated read-only connection. No owner session is
// needed. Retention is opt-in and affects only the technical journal.
func (s *Server) diagnosticTick(now time.Time) {
	if !s.writeMu.TryLock() {
		return
	}
	defer s.writeMu.Unlock()
	p, e := s.S.Prefs()
	if e != nil {
		return
	}
	if diagnosticDue(s.diagnosticStatus(), store.Text(p, "integrityFrequency"), now) {
		s.startDiagnostic()
	}
	if s.protected.Load() {
		return
	}
	if days, e := strconv.Atoi(store.Text(p, "journalRetentionDays")); e == nil && days > 0 {
		if s.journalPruneDays == days && now.Sub(s.journalPrunedAt) < 24*time.Hour {
			return
		}
		// At most daily unless retention changes. Keep the entire cutoff day.
		cutoff := now.UTC().AddDate(0, 0, -days).Format("2006-01-02")
		_, e = s.S.DB.Exec("DELETE FROM journal WHERE at<?", cutoff)
		if e != nil {
			log.Print("technical journal retention failed")
		} else {
			s.journalPruneDays = days
			s.journalPrunedAt = now
		}
	} else {
		s.journalPruneDays = 0
		s.journalPrunedAt = time.Time{}
	}
}
