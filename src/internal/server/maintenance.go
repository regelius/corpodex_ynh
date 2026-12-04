package server

import (
	"context"
	"corpodex/internal/store"
	"log"
	"time"
)

// The internal reminder worker runs even with no browser session. It retries
// on each tick, and inserts notices idempotently after downtime.
func (s *Server) RunMaintenance(ctx context.Context) {
	go s.runDiagnosticScheduler(ctx)
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	run := func() {
		if s.protected.Load() || !s.writeMu.TryLock() {
			return
		}
		changed, e := s.S.ReminderTick(time.Now())
		if e != nil {
			log.Print("reminder maintenance failed")
			s.writeMu.Unlock()
			return
		}
		if changed {
			s.Notify()
		}
		var claim store.MailClaim
		if s.LocalMail {
			claim, e = s.S.ClaimReminderMail(time.Now())
		}
		s.writeMu.Unlock()
		if e != nil {
			log.Print("reminder mail reservation failed")
			return
		}
		if claim.Notice != "" {
			accepted := sendLocalReminder(ctx, claim.Address, s.Origin) == nil
			s.writeMu.Lock()
			e = s.S.FinishReminderMail(claim.Notice, accepted, time.Now())
			s.writeMu.Unlock()
			if e != nil || !accepted {
				log.Print("reminder mail submission uncertain")
			}
			s.Notify()
		}
	}
	run()
	s.indexOneDocument()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			run()
			s.indexOneDocument()
		}
	}
}

func (s *Server) runDiagnosticScheduler(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	s.diagnosticTick(time.Now())
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.diagnosticTick(now)
		}
	}
}
