package sqlite

import (
	"fmt"
	"time"
)

// dbTime scans a non-nullable RFC3339Nano TEXT timestamp column into a
// time.Time. It keeps the parsing logic in one place so entity scanners stay
// readable.
type dbTime time.Time

// Scan implements sql.Scanner for dbTime.
func (t *dbTime) Scan(v any) error {
	switch s := v.(type) {
	case string:
		if s == "" {
			*t = dbTime(time.Time{})
			return nil
		}
		parsed, err := parseTime(s)
		if err != nil {
			return err
		}
		*t = dbTime(parsed)
		return nil
	case []byte:
		return t.Scan(string(s))
	case time.Time:
		*t = dbTime(s)
		return nil
	case nil:
		*t = dbTime(time.Time{})
		return nil
	default:
		return fmt.Errorf("sqlite: cannot scan %T into time", v)
	}
}

// Time returns the scanned time.Time value.
func (t dbTime) Time() time.Time { return time.Time(t) }

// dbNullTime scans a nullable RFC3339Nano TEXT timestamp column into a
// *time.Time. NULL maps to nil.
type dbNullTime struct {
	t *time.Time
}

// Scan implements sql.Scanner for dbNullTime.
func (n *dbNullTime) Scan(v any) error {
	if v == nil {
		n.t = nil
		return nil
	}
	var d dbTime
	if err := d.Scan(v); err != nil {
		return err
	}
	t := d.Time()
	n.t = &t
	return nil
}

// Time returns the scanned *time.Time value (nil when the column was NULL).
func (n dbNullTime) Time() *time.Time { return n.t }
