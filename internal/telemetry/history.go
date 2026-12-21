// Package telemetry owns the local-only usage history.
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
	"math/big"
	"os"
	"path/filepath"
	"strings"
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
	InputTokens  string   `json:"inputTokens,omitempty"`
	OutputTokens string   `json:"outputTokens,omitempty"`
	InputKnown   int      `json:"inputKnown,omitempty"`
	OutputKnown  int      `json:"outputKnown,omitempty"`
	Estimate     *float64 `json:"estimate"`
}

type Report struct {
	Loading     bool  `json:"loading,omitempty"`
	Retention   int   `json:"retention"`
	Days        []Day `json:"days"`
	Skipped     int   `json:"skipped"`
	Unavailable bool  `json:"unavailable,omitempty"`
}

const originalSchema = `CREATE TABLE runs (
 id BLOB PRIMARY KEY CHECK(length(id)=32),
 day TEXT NOT NULL CHECK(length(day)=10 AND day=date(day)),
 harness TEXT NOT NULL CHECK(harness IN ('codex','claude','opencode')),
 outcome TEXT NOT NULL CHECK(outcome IN ('completed','failed','interrupted','timeout','output_limit','launch_error')),
 seconds REAL NOT NULL CHECK(seconds>=0),
 estimate REAL CHECK(estimate>=0)
) STRICT, WITHOUT ROWID`

const columns = ", input_tokens TEXT, output_tokens TEXT"

var schema = strings.Replace(originalSchema, ") STRICT", columns+") STRICT", 1)

var errInvalid = errors.New("invalid telemetry history")

// Sync serializes imports, including the source read, across processes.
// The checkout never supplies a SQLite filename, journal path or SQL statement.
// specs/004-factory-console.md:77
func Sync(ctx context.Context, root string, now time.Time, days int) (Report, error) {
	return syncHistory(ctx, root, now, days, true)
}

func syncHistory(ctx context.Context, root string, now time.Time, days int, console bool) (Report, error) {
	if days < 1 || days > 365 {
		return Report{}, errInvalid
	}
	// Opening an empty checkout must not create runtime state.
	if _, err := os.Lstat(filepath.Join(root, ".factory")); errors.Is(err, os.ErrNotExist) {
		return Report{Days: []Day{}, Retention: days}, nil
	}

	file, err := statefile.Open(ctx, root, statefile.Names{History: "telemetry.sqlite", Lock: "telemetry.lock", Temporary: "telemetry-"}, true, statefile.Ops{})
	if err != nil {
		return Report{}, err
	}
	defer file.Close()
	if err = file.Acquire(ctx, console); err != nil {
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
	schemaChanged, err := prepareSchema(ctx, db, fresh)
	if err != nil {
		return Report{}, err
	}
	report, changed, err := importRuns(ctx, db, ledger.Activity(), now.UTC(), days, console)
	if err != nil {
		return Report{}, err
	}
	if schemaChanged || changed {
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

// Creating or upgrading a schema must publish a new image even when the
// transaction changes no rows (for example, a rotated, empty ledger).
func prepareSchema(ctx context.Context, db *sql.DB, fresh bool) (bool, error) {
	if fresh {
		_, err := db.ExecContext(ctx, schema)
		return true, err
	}
	var count int
	var ddl, integrity string
	if err := db.QueryRowContext(ctx, "SELECT count(*), coalesce(min(sql),'') FROM sqlite_schema").Scan(&count, &ddl); err != nil {
		return false, err
	}
	if count != 1 || (ddl != schema && ddl != originalSchema) {
		return false, errInvalid
	}
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&integrity); err != nil {
		return false, err
	}
	if integrity != "ok" {
		return false, errInvalid
	}
	// A NULL date() passes a SQLite CHECK. Reject it before retention can
	// silently prune evidence of damage from an existing image.
	var invalid bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM runs WHERE date(day) IS NOT day)").Scan(&invalid); err != nil {
		return false, err
	}
	if invalid {
		return false, errInvalid
	}
	// The first development build had no token counters. Use the same
	// canonical CREATE statement for upgraded and new images.
	if ddl == originalSchema {
		_, err := db.ExecContext(ctx, "ALTER TABLE runs RENAME TO previous; "+schema+
			"; INSERT INTO runs(id,day,harness,outcome,seconds,estimate) SELECT id,day,harness,outcome,seconds,estimate FROM previous; DROP TABLE previous")
		return true, err
	}
	return false, nil
}

func importRuns(ctx context.Context, db *sql.DB, runs []budget.Activity, now time.Time, days int, console bool) (Report, bool, error) {
	report := Report{Retention: days}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return report, false, err
	}
	defer func() { _ = tx.Rollback() }()
	first, last := now.AddDate(0, 0, 1-days).Format(time.DateOnly), now.Format(time.DateOnly)
	if _, err = tx.ExecContext(ctx, "DELETE FROM runs WHERE day < ? OR day > ?", first, last); err != nil {
		return report, false, err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO runs(id,day,harness,outcome,seconds,estimate,input_tokens,output_tokens)
		VALUES(?,?,?,?,?,?,NULLIF(?,''),NULLIF(?,'')) ON CONFLICT(id) DO UPDATE SET
		day=excluded.day,harness=excluded.harness,outcome=excluded.outcome,seconds=excluded.seconds,estimate=excluded.estimate,
		input_tokens=excluded.input_tokens,output_tokens=excluded.output_tokens
		WHERE (day,harness,outcome,seconds,estimate,input_tokens,output_tokens) IS NOT
		(excluded.day,excluded.harness,excluded.outcome,excluded.seconds,excluded.estimate,excluded.input_tokens,excluded.output_tokens)`)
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
		// The ledger validates these values. Bind numbers, avoiding a
		// second, potentially different decimal conversion inside SQLite.
		seconds, err := r.Seconds.Float64()
		if err != nil || !finite(seconds) || seconds < 0 {
			return report, false, errInvalid
		}
		var cost any
		if r.Estimate != nil {
			estimate, err := r.Estimate.Float64()
			if err != nil || !finite(estimate) || estimate < 0 {
				return report, false, errInvalid
			}
			cost = estimate
		}
		if _, err = stmt.ExecContext(ctx, id[:], day, r.Harness, r.Outcome, seconds, cost, canonicalCounter(r.InputTokens), canonicalCounter(r.OutputTokens)); err != nil {
			return report, false, err
		}
	}
	if console {
		report.Days, err = daily(ctx, tx)
		if err != nil {
			return report, false, err
		}
	}
	var changes int
	if err = tx.QueryRowContext(ctx, "SELECT total_changes()").Scan(&changes); err != nil {
		return report, false, err
	}
	return report, changes != 0, tx.Commit()
}

func canonicalCounter(raw string) string {
	if raw == "-0" {
		return "0"
	}
	return raw
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

// SQLite integer sums can overflow and floating-point sums lose precision.
// Accumulate both counters as exact integers, preserving missing versus zero.
func addTokens(total *big.Int, count *int, raw sql.NullString) error {
	if !raw.Valid {
		return nil
	}
	var n big.Int
	if len(raw.String) > 309 {
		return errInvalid
	}
	// Budget JSON permits the integer -0. Store canonical zero on import.
	if _, ok := n.SetString(raw.String, 10); !ok || n.Sign() < 0 || raw.String != n.String() {
		return errInvalid
	}
	total.Add(total, &n)
	*count++
	return nil
}

func daily(ctx context.Context, tx *sql.Tx) ([]Day, error) {
	rows, err := tx.QueryContext(ctx, `SELECT day,outcome!='completed',seconds,estimate,input_tokens,output_tokens
		FROM runs ORDER BY day DESC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []Day{}
	var input, output big.Int
	for rows.Next() {
		var day string
		var unsuccessful int
		var seconds float64
		var estimate sql.NullFloat64
		var in, out sql.NullString
		if err = rows.Scan(&day, &unsuccessful, &seconds, &estimate, &in, &out); err != nil {
			return nil, err
		}
		if len(result) == 0 || result[len(result)-1].Day != day {
			if _, err = time.Parse(time.DateOnly, day); err != nil {
				return nil, errInvalid
			}
			result = append(result, Day{Day: day})
			input.SetInt64(0)
			output.SetInt64(0)
		}
		d := &result[len(result)-1]
		d.Runs++
		d.Unsuccessful += unsuccessful
		d.Seconds += seconds
		if estimate.Valid {
			if d.Estimate == nil {
				d.Estimate = new(float64)
			}
			*d.Estimate += estimate.Float64
			d.Known++
		}
		if !finite(d.Seconds) || d.Estimate != nil && !finite(*d.Estimate) ||
			addTokens(&input, &d.InputKnown, in) != nil || addTokens(&output, &d.OutputKnown, out) != nil {
			return nil, errInvalid
		}
		if in.Valid {
			d.InputTokens = input.String()
		}
		if out.Valid {
			d.OutputTokens = output.String()
		}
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
