// Package telemetry owns the optional, local-only usage history.
// specs/004-factory-console.md:70
package telemetry

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"io"
	"math"
	"time"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/statefile"
	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/vfs"
	"github.com/ncruces/go-sqlite3/vfs/memdb"
)

// Day counts ended invocations by UTC start date. Missing costs are not zero.
type Day struct {
	Day          string   `json:"day"`
	Runs         int      `json:"runs"`
	Unsuccessful int      `json:"unsuccessful"`
	Seconds      float64  `json:"seconds"`
	Known        int      `json:"known"`
	Estimate     *float64 `json:"estimate"`
}

type Report struct {
	Days        []Day `json:"days"`
	Skipped     int   `json:"skipped"`
	Unavailable bool  `json:"unavailable,omitempty"`
}

const schema = `CREATE TABLE runs (
 id BLOB PRIMARY KEY CHECK(length(id)=32),
 day TEXT NOT NULL CHECK(length(day)=10 AND day=date(day)),
 harness TEXT NOT NULL CHECK(harness IN ('codex','claude','opencode')),
 outcome TEXT NOT NULL CHECK(outcome IN ('completed','failed','interrupted','timeout','output_limit','launch_error')),
 seconds REAL NOT NULL CHECK(seconds>=0),
 estimate REAL CHECK(estimate>=0)
) STRICT, WITHOUT ROWID`

var errInvalid = errors.New("invalid telemetry history")

// Sync serializes imports, including the source read, across console processes.
// The checkout never supplies a SQLite filename, journal path or SQL statement.
// specs/004-factory-console.md:77
func Sync(ctx context.Context, root string, now time.Time) (Report, error) {
	file, err := statefile.Open(ctx, root, statefile.Names{History: "telemetry.sqlite", Lock: "telemetry.lock", Temporary: "telemetry-"}, true, statefile.Ops{})
	if err != nil {
		return Report{}, err
	}
	defer file.Close()
	if err = file.Acquire(ctx, true); err != nil {
		return Report{}, err
	}
	ledger, err := budget.NewLedger(root).Read(ctx)
	if err != nil {
		return Report{}, err
	}
	var data []byte
	err = file.Read(ctx, func(_ context.Context, r io.Reader) error {
		var readErr error
		data, readErr = io.ReadAll(io.LimitReader(r, statefile.Limit+1))
		if readErr != nil {
			return readErr
		}
		if len(data) < 4096 || len(data) > statefile.Limit || len(data)%4096 != 0 ||
			string(data[:16]) != "SQLite format 3\x00" || data[16] != 16 || data[17] != 0 || data[18] != 1 || data[19] != 1 {
			return errInvalid
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	fresh := data == nil
	name := rand.Text()
	memdb.Create(name, data)
	defer memdb.Delete(name)
	db, err := driver.Open("file:/"+name+"?vfs=memdb", func(c *sqlite3.Conn) error {
		if _, err := c.Config(sqlite3.DBCONFIG_DEFENSIVE, true); err != nil {
			return err
		}
		if _, err := c.Config(sqlite3.DBCONFIG_TRUSTED_SCHEMA, false); err != nil {
			return err
		}
		return c.Exec("PRAGMA page_size=4096; PRAGMA temp_store=MEMORY; PRAGMA max_page_count=8192; PRAGMA secure_delete=ON")
	})
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	if err = checkSchema(ctx, db, fresh); err != nil {
		return Report{}, err
	}
	report, changed, err := importRuns(ctx, db, ledger.Activity(), now.UTC())
	if err != nil {
		return Report{}, err
	}
	if fresh || changed {
		image, err := readImage(name)
		if err != nil {
			return Report{}, err
		}
		if err = file.Publish(ctx, image); err != nil {
			return Report{}, err
		}
	}
	return report, nil
}

func checkSchema(ctx context.Context, db *sql.DB, fresh bool) error {
	if fresh {
		_, err := db.ExecContext(ctx, schema)
		return err
	}
	var count int
	var ddl, integrity string
	if err := db.QueryRowContext(ctx, "SELECT count(*), coalesce(min(sql),'') FROM sqlite_schema").Scan(&count, &ddl); err != nil {
		return err
	}
	if count != 1 || ddl != schema {
		return errInvalid
	}
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&integrity); err != nil {
		return err
	}
	if integrity != "ok" {
		return errInvalid
	}
	// A NULL date() passes a SQLite CHECK. Reject it before retention can
	// silently prune evidence of damage from an existing image.
	var invalid bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM runs WHERE date(day) IS NOT day)").Scan(&invalid); err != nil {
		return err
	}
	if invalid {
		return errInvalid
	}
	return nil
}

func importRuns(ctx context.Context, db *sql.DB, runs []budget.Activity, now time.Time) (Report, bool, error) {
	var report Report
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return report, false, err
	}
	defer func() { _ = tx.Rollback() }()
	first, last := now.AddDate(0, 0, -89).Format(time.DateOnly), now.Format(time.DateOnly)
	if _, err = tx.ExecContext(ctx, "DELETE FROM runs WHERE day < ? OR day > ?", first, last); err != nil {
		return report, false, err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO runs(id,day,harness,outcome,seconds,estimate)
		VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET
		day=excluded.day,harness=excluded.harness,outcome=excluded.outcome,seconds=excluded.seconds,estimate=excluded.estimate
		WHERE (day,harness,outcome,seconds,estimate) IS NOT (excluded.day,excluded.harness,excluded.outcome,excluded.seconds,excluded.estimate)`)
	if err != nil {
		return report, false, err
	}
	defer func() { _ = stmt.Close() }()
	withdraw, err := tx.PrepareContext(ctx, "DELETE FROM runs WHERE id=?")
	if err != nil {
		return report, false, err
	}
	defer func() { _ = withdraw.Close() }()
	for _, r := range runs {
		id := sha256.Sum256([]byte(r.ID))
		start, parseErr := time.Parse(time.RFC3339, r.Started)
		day := start.UTC().Format(time.DateOnly)
		if r.Status != "completed" || parseErr != nil || day > last || day < first {
			// A correction supersedes the previous row. Absence after
			// ledger rotation does not.
			if r.Status == "completed" && (parseErr != nil || day > last) {
				report.Skipped++
			}
			if _, err = withdraw.ExecContext(ctx, id[:]); err != nil {
				return report, false, err
			}
			continue
		}
		var cost any
		if r.Estimate != nil {
			cost = r.Estimate.String()
		}
		if _, err = stmt.ExecContext(ctx, id[:], day, r.Harness, r.Outcome, r.Seconds.String(), cost); err != nil {
			return report, false, err
		}
	}
	report.Days, err = daily(ctx, tx)
	if err != nil {
		return report, false, err
	}
	var changes int
	if err = tx.QueryRowContext(ctx, "SELECT total_changes()").Scan(&changes); err != nil {
		return report, false, err
	}
	return report, changes != 0, tx.Commit()
}

func daily(ctx context.Context, tx *sql.Tx) ([]Day, error) {
	rows, err := tx.QueryContext(ctx, `SELECT day,count(*),sum(outcome!='completed'),sum(seconds),count(estimate),sum(estimate)
		FROM runs GROUP BY day ORDER BY day DESC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []Day{}
	for rows.Next() {
		var d Day
		if err = rows.Scan(&d.Day, &d.Runs, &d.Unsuccessful, &d.Seconds, &d.Known, &d.Estimate); err != nil {
			return nil, err
		}
		if _, err = time.Parse(time.DateOnly, d.Day); err != nil || math.IsInf(d.Seconds, 0) || d.Estimate != nil && math.IsInf(*d.Estimate, 0) {
			return nil, errInvalid
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

// memdb supports aligned reads within a sector. Copy exactly one SQLite page
// at a time after commit while the single connection is idle.
func readImage(name string) ([]byte, error) {
	f, _, err := vfs.Find("memdb").Open("/"+name, vfs.OPEN_MAIN_DB|vfs.OPEN_READONLY)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	size, err := f.Size()
	if err != nil || size <= 0 || size > statefile.Limit || size%4096 != 0 {
		return nil, errInvalid
	}
	image := make([]byte, size)
	for i := 0; i < len(image); i += 4096 {
		if _, err = f.ReadAt(image[i:i+4096], int64(i)); err != nil {
			return nil, err
		}
	}
	return image, nil
}
