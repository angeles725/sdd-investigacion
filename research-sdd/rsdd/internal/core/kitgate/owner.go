package kitgate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// ownerName is the owner record, next to gate.lock in the state dir (kit issue #2869). It is advisory text for whoever
// waits for the lock, never a lock: the flock on gate.lock alone decides who holds it.
const ownerName = "gate.lock.owner"

const (
	// noteEvery is how often a waiting gate says who holds the lock (the first note is at once).
	noteEvery = 60 * time.Second
	// cmdWidth cuts the holder's command in a note (kitmaint.OneLine marks the cut with "...").
	cmdWidth = 200
)

// Owner is who took gate.lock: the process that runs the gate (`rsdd maint gate`, `rsdd maint pr-pipeline`, the merge
// train), written right after the lock was taken and removed before it is released. Start is proc.Identity's start-time
// token of Pid (0 where the platform has none), so a reused pid is told from the process that wrote the record.
type Owner struct {
	Pid   int    `json:"pid"`
	Start uint64 `json:"start"`
	Label string `json:"label"`
	Cmd   string `json:"cmd"`
	Since int64  `json:"since"` // unix seconds the lock was taken
}

// OwnerFile is the path of the owner record of the lock in state.
func OwnerFile(state string) string { return filepath.Join(state, ownerName) }

// PutOwner writes the record: a temporary file in the same directory, renamed over the record, so a reader sees the
// old record or the new one and never half of one. A record that was left behind is replaced.
func PutOwner(state string, rec Owner) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	tmp := OwnerFile(state) + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o666); err != nil {
		return err
	}
	if err := os.Rename(tmp, OwnerFile(state)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// takeOwnership records this process as the holder and returns the release that removes the record. Best effort: the
// record is advisory, so a state dir that will not take it never fails a gate; the stale record of a holder that
// never released is removed first, so a failed write cannot leave a wrong name behind.
func takeOwnership(o *Opts, state, cmd string) (release func()) {
	_ = os.Remove(OwnerFile(state))
	start, _ := proc.Identity(os.Getpid())
	if err := PutOwner(state, Owner{Pid: os.Getpid(), Start: start, Label: o.Label, Cmd: cmd, Since: o.now().Unix()}); err != nil {
		return func() {}
	}
	return func() { _ = os.Remove(OwnerFile(state)) }
}

// now is the runner's clock; every caller sets one (a Runner without it reads ages as 0).
func (o *Opts) now() time.Time {
	if o.R != nil && o.R.Now != nil {
		return o.R.Now()
	}
	return time.Time{}
}

// Words of a holder description, in the notes and in the timeout line.
const (
	holderStale = "holder unknown (stale record)"
	holderNone  = "holder unknown (no owner record)"
)

// holder says who holds the lock in state, from its owner record: ok is false when there is no record at all. A record
// is believed only while its process is alive and still the one that wrote it (pid alive and start time equal);
// anything else (a dead pid, a reused pid, a record that does not parse) reads "holder unknown (stale record)".
func holder(state string, now time.Time) (desc string, ok bool) {
	data, err := os.ReadFile(OwnerFile(state))
	if err != nil {
		return holderNone, false
	}
	var rec Owner
	if json.Unmarshal(data, &rec) != nil || rec.Pid <= 0 {
		return holderStale, true
	}
	start, alive := proc.Identity(rec.Pid)
	if !alive || (rec.Start != 0 && start != 0 && rec.Start != start) {
		return holderStale, true
	}
	age := max(now.Sub(time.Unix(rec.Since, 0)), 0).Round(time.Second)
	return fmt.Sprintf("held by pid %d, label %s, age %s, command: %s",
		rec.Pid, kitmaint.OneLine(rec.Label, 60), age, kitmaint.OneLine(rec.Cmd, cmdWidth)), true
}

// waitNotes wraps the lock wait's sleep: the first time the lock is found held, and then every noteEvery of waiting, a
// note names the holder on o.Live (the buffered stdout of rsdd would show it only when the command returns). Time is
// the sum of the sleeps the wait asks for, the same count the lock timeout is judged by.
func (o *Opts) waitNotes(state, timeout string) func(time.Duration) {
	var waited, next time.Duration
	return func(d time.Duration) {
		if o.Live != nil && waited >= next {
			next += noteEvery
			desc, _ := holder(state, o.now())
			fmt.Fprintf(o.Live, "%s: waiting for %s/gate.lock (waited %s of %ss): %s\n", Tool, state, waited.Round(time.Second), timeout, desc)
		}
		waited += d
		o.R.Sleep(d)
	}
}
