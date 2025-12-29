# gotypes

Go packages for normalizing date and datetime information from different APIs. These packages provide flexible parsing, formatting, and serialization for dates and datetimes with support for multiple input formats and configurable output formats.

## Features

- **Flexible Input Parsing**: Automatically parses multiple date/datetime formats from different APIs
- **Configurable Output**: Customize the output format for dates and datetimes
- **JSON/XML Support**: Built-in JSON and XML marshalling/unmarshalling
- **Database Integration**: Implements `sql.Scanner` and `driver.Valuer` for database compatibility
- **Null Support**: Separate types for nullable dates and datetimes
- **Zero Value Handling**: Properly handles empty strings, null values, and zero times

## Installation

```bash
go get github.com/fishpunt/gotypes/pkg/date
go get github.com/fishpunt/gotypes/pkg/datetime
```

## Date Package

The `date` package provides a `Date` type for handling date-only values (without time components).

### Basic Usage

```go
package main

import (
    "fmt"
    "time"
    "github.com/fishpunt/gotypes/pkg/date"
)

func main() {
    // Create a new date from time.Time
    now := time.Now()
    d := date.NewDate(&now)
    fmt.Println(d.String()) // Output: 2022-03-07 (default format)

    // Create from nil (uses current time)
    d2 := date.NewDate(nil)
    fmt.Println(d2.String())
}
```

### JSON Marshalling/Unmarshalling

The `Date` type automatically handles JSON serialization:

```go
type User struct {
    Name      string    `json:"name"`
    BirthDate date.Date `json:"birth_date"`
}

// Unmarshal JSON with various date formats
jsonStr := `{"name":"John","birth_date":"2022-03-07"}`
var user User
json.Unmarshal([]byte(jsonStr), &user)
fmt.Println(user.BirthDate.String()) // 2022-03-07

// Also handles datetime strings (extracts date portion)
jsonStr2 := `{"name":"Jane","birth_date":"2023-01-04T15:36:22"}`
json.Unmarshal([]byte(jsonStr2), &user)
fmt.Println(user.BirthDate.String()) // 2023-01-04

// Handles null and empty strings
jsonStr3 := `{"name":"Bob","birth_date":null}`
json.Unmarshal([]byte(jsonStr3), &user)
fmt.Println(user.BirthDate.Valid) // false
```

### XML Marshalling/Unmarshalling

```go
type Event struct {
    XMLName   xml.Name  `xml:"event"`
    EventDate date.Date `xml:"event_date"`
}

xmlStr := `<event><event_date>2022-03-07</event_date></event>`
var event Event
xml.Unmarshal([]byte(xmlStr), &event)
```

### Database Integration

The `Date` type implements `sql.Scanner` and `driver.Valuer`:

```go
type User struct {
    ID        int
    BirthDate date.Date `db:"birth_date"`
}

// Scan from database
var user User
row.Scan(&user.ID, &user.BirthDate)

// Insert into database
db.Exec("INSERT INTO users (birth_date) VALUES (?)", user.BirthDate)
```

### Date Comparison

```go
d := date.NewDate(&someTime)
otherTime := time.Date(2022, 3, 7, 15, 30, 0, 0, time.UTC)

// Compare dates (ignores time component)
if d.EqualTo(otherTime) {
    fmt.Println("Same date!")
}
```

### Configuration

Customize input and output formats:

```go
// Set custom output format
date.SetOutputLayout("01/02/2006")
fmt.Println(d.String()) // Output: 03/07/2022

// Add custom input formats
date.SetInputLayout("01/02/2006", "Jan 2, 2006")

// Check current settings
fmt.Println(date.OutputLayout())      // Current output format
fmt.Println(date.InputLayout())       // All supported input formats
```

**Default Input Formats:**
- `2006-01-02` (ISO date format)
- `2006-01-02T15:04:05` (datetime without timezone)
- `2006-01-02T15:04:05Z07:00` (datetime with timezone)
- `2006-01-02T15:04:05-07:00` (datetime with offset)
- `RFC3339` format

**Default Output Format:** `2006-01-02`

## DateTime Package

The `datetime` package provides a `DateTime` type for handling date and time values.

### Basic Usage

```go
package main

import (
    "fmt"
    "time"
    "github.com/fishpunt/gotypes/pkg/datetime"
)

func main() {
    // Create a new datetime from time.Time
    now := time.Now()
    dt := datetime.NewDateTime(&now)
    fmt.Println(dt.String()) // Output: 2022-03-07T15:30:45Z (RFC3339 format)

    // Create from nil (uses current time)
    dt2 := datetime.NewDateTime(nil)
}
```

### JSON Marshalling/Unmarshalling

```go
type Post struct {
    Title       string           `json:"title"`
    CreatedAt   datetime.DateTime `json:"created_at"`
}

// Unmarshal JSON with various datetime formats
jsonStr := `{"title":"Hello","created_at":"2022-03-07T15:30:45Z"}`
var post Post
json.Unmarshal([]byte(jsonStr), &post)

// Handles multiple formats automatically
jsonStr2 := `{"title":"World","created_at":"2015-02-02T11:04:57.497"}`
json.Unmarshal([]byte(jsonStr2), &post)

// Handles null values
jsonStr3 := `{"title":"Test","created_at":null}`
json.Unmarshal([]byte(jsonStr3), &post)
fmt.Println(post.CreatedAt.Valid) // false
```

### XML Marshalling/Unmarshalling

```go
type Article struct {
    XMLName   xml.Name         `xml:"article"`
    Published datetime.DateTime `xml:"published"`
}

xmlStr := `<article><published>2022-03-07T15:30:45Z</published></article>`
var article Article
xml.Unmarshal([]byte(xmlStr), &article)
```

### Database Integration

```go
type Post struct {
    ID        int
    CreatedAt datetime.DateTime `db:"created_at"`
}

// Scan from database
var post Post
row.Scan(&post.ID, &post.CreatedAt)

// Insert into database
db.Exec("INSERT INTO posts (created_at) VALUES (?)", post.CreatedAt)
```

### Date Comparison

```go
dt := datetime.NewDateTime(&someTime)
otherTime := time.Date(2022, 3, 7, 15, 30, 0, 0, time.UTC)

// Compare dates (ignores time component)
if dt.DateEqual(otherTime) {
    fmt.Println("Same date!")
}
```

### Configuration

```go
// Set custom output format
datetime.SetOutputLayout("2006-01-02 15:04:05")
fmt.Println(dt.String()) // Output: 2022-03-07 15:30:45

// Add custom input formats
datetime.SetInputLayout("2006-01-02 15:04:05", "Jan 2, 2006 3:04 PM")

// Check current settings
fmt.Println(datetime.OutputLayout())      // Current output format
fmt.Println(datetime.InputLayout())       // All supported input formats
```

**Default Input Formats:**
- `RFC3339` (2006-01-02T15:04:05Z07:00)
- `2006-01-02T15:04:05` (datetime without timezone)
- `2006-01-02T15:04:05Z07:00` (datetime with timezone)

**Default Output Format:** `RFC3339`

## Null Types

For nullable dates and datetimes, use `NullDate` and `NullDateTime`. These types marshal to `null` in JSON when invalid, rather than empty strings.

### NullDate

```go
import "github.com/fishpunt/gotypes/pkg/date"

type User struct {
    Name      string         `json:"name"`
    BirthDate date.NullDate `json:"birth_date"`
}

// Valid date
user := User{
    Name: "John",
    BirthDate: date.NewNullDate(&someTime),
}
jsonData, _ := json.Marshal(user)
// {"name":"John","birth_date":"2022-03-07"}

// Invalid/null date
user2 := User{
    Name: "Jane",
    BirthDate: date.NullDate{Date: date.Date{Valid: false}},
}
jsonData2, _ := json.Marshal(user2)
// {"name":"Jane","birth_date":null}
```

### NullDateTime

```go
import "github.com/fishpunt/gotypes/pkg/datetime"

type Post struct {
    Title     string              `json:"title"`
    UpdatedAt datetime.NullDateTime `json:"updated_at"`
}

// Valid datetime
post := Post{
    Title: "Hello",
    UpdatedAt: datetime.NewNullDateTime(&someTime),
}
jsonData, _ := json.Marshal(post)
// {"title":"Hello","updated_at":"2022-03-07T15:30:45Z"}

// Invalid/null datetime
post2 := Post{
    Title: "World",
    UpdatedAt: datetime.NullDateTime{DateTime: datetime.DateTime{Valid: false}},
}
jsonData2, _ := json.Marshal(post2)
// {"title":"World","updated_at":null}
```

## Handling Invalid Values

Both `Date` and `DateTime` types have a `Valid` field to check if the value is valid:

```go
d := date.Date{}
json.Unmarshal([]byte(`""`), &d)
if !d.Valid {
    fmt.Println("Date is invalid/empty")
}

// String() returns empty string for invalid Date/DateTime
fmt.Println(d.String()) // ""

// NullDate/NullDateTime return "null" for invalid values
nd := date.NullDate{Date: date.Date{Valid: false}}
fmt.Println(nd.String()) // "null"
```

## Examples

### Working with API Responses

```go
// API returns dates in various formats
type APIResponse struct {
    UserID    int            `json:"user_id"`
    Created   date.Date      `json:"created"`      // "2022-03-07" or "2023-01-04T15:36:22"
    Updated   datetime.DateTime `json:"updated"`    // "2022-03-07T15:30:45Z" or "2015-02-02T11:04:57.497"
    DeletedAt datetime.NullDateTime `json:"deleted_at"` // null or datetime string
}

// All formats are automatically parsed
resp := `{
    "user_id": 123,
    "created": "2022-03-07",
    "updated": "2022-03-07T15:30:45Z",
    "deleted_at": null
}`
var apiResp APIResponse
json.Unmarshal([]byte(resp), &apiResp)
```

### Custom Format Configuration

```go
// Configure at application startup
func init() {
    // Set output format for dates
    date.SetOutputLayout("January 2, 2006")

    // Add custom input formats from a specific API
    date.SetInputLayout("02/01/2006", "02-Jan-2006")
    datetime.SetInputLayout("2006-01-02 15:04:05", "01/02/2006 3:04 PM")
}
```

### Database Operations

```go
// Using with database/sql
type User struct {
    ID        int
    Name      string
    BirthDate date.Date
    CreatedAt datetime.DateTime
}

// Query
var user User
row := db.QueryRow("SELECT id, name, birth_date, created_at FROM users WHERE id = ?", 1)
row.Scan(&user.ID, &user.Name, &user.BirthDate, &user.CreatedAt)

// Insert
_, err := db.Exec(
    "INSERT INTO users (name, birth_date, created_at) VALUES (?, ?, ?)",
    "John Doe",
    user.BirthDate,
    user.CreatedAt,
)
```
