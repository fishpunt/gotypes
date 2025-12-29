package datetime

import (
	"database/sql/driver"
	"fmt"
	"time"
)

type NullDateTime struct {
	DateTime
}

func NewNullDateTime(src *time.Time) NullDateTime {
	if src == nil {
		now := time.Now()
		src = &now
	}

	dt := NullDateTime{}
	dt.Time = *src
	dt.Valid = true

	return dt
}

// String
// String returns "null" for invalid values, otherwise returns the formatted time
func (dt NullDateTime) String() string {
	if !dt.Valid {
		return "null"
	}
	return dt.DateTime.String()
}

// MarshalJSON
func (dt NullDateTime) MarshalJSON() ([]byte, error) {
	if !dt.Valid {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf("%q", dt.String())), nil
}

// Value
// Value implements the driver Valuer interface.
func (dt NullDateTime) Value() (driver.Value, error) {
	if !dt.Valid {
		return nil, nil
	}
	return dt.Time, nil
}
