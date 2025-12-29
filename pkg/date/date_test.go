package date

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDateUnmarshalXML(t *testing.T) {
	// Test case 1: Valid Date
	dateStr := "2022-03-07"
	xmlStr := "<Date>" + dateStr + "</Date>"

	dt := &Date{}
	err := xml.Unmarshal([]byte(xmlStr), dt)
	if err != nil {
		t.Fatalf("Failed to unmarshal XML: %s", err)
	}

	expectedDate, _ := time.Parse("2006-01-02", dateStr)
	if !dt.Valid || !dt.Time.Equal(expectedDate) {
		t.Errorf("Unexpected result. Expected: %s, Got: %s", expectedDate, dt.Time)
	}

	// Test case 2: Empty Date
	emptyXMLStr := "<Date></Date>"
	emptyDt := &Date{}
	err = xml.Unmarshal([]byte(emptyXMLStr), emptyDt)
	if err != nil {
		t.Fatalf("Failed to unmarshal XML: %s", err)
	}
	if emptyDt.Valid {
		t.Errorf("Expected Date to be invalid, but it is valid")
	}

	// Test case 3: Invalid Date
	invalidXMLStr := "<Date>invalid</Date>"
	invalidDt := &Date{}
	err = xml.Unmarshal([]byte(invalidXMLStr), invalidDt)
	expectedError := "parsing time \"invalid\" as \"2006-01-02\": cannot parse \"invalid\" as \"2006\""
	if err == nil || err.Error() != expectedError {
		t.Errorf("Expected error: %s, but got: %v", expectedError, err)
	}
	if invalidDt.Valid {
		t.Errorf("Expected Date to be invalid, but it is valid")
	}

	// Test case 4: Valid DateTime
	date2Str := "2023-01-04T15:36:22"
	xml2Str := "<Date>" + date2Str + "</Date>"

	dt2 := &Date{}
	err = xml.Unmarshal([]byte(xml2Str), dt2)
	if err != nil {
		t.Fatalf("Failed to unmarshal XML: %s", err)
	}

	expected2Date, _ := time.Parse("2006-01-02T15:04:05", date2Str)
	if !dt2.Valid || dt2.Time.Format("2006-01-02") != expected2Date.Format("2006-01-02") {
		t.Errorf("Unexpected result. Expected: %s, Got: %s", expected2Date.Format("2006-01-02"), dt2.Time.Format("2006-01-02"))
	}
}

func TestDateUnmarshalJson(t *testing.T) {
	// Test case 1: Valid DateTime
	dateStr := "2022-03-07"
	jsonStr := "\"" + dateStr + "\""

	dt := &Date{}
	err := dt.UnmarshalJSON([]byte(jsonStr))
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %s", err)
	}

	expectedDate, _ := time.Parse("2006-01-02", dateStr)
	if !dt.Valid || dt.Time != expectedDate {
		t.Errorf("Unexpected result. Expected: %s, Got: %s", expectedDate, dt.Time)
	}

	// Test case 2: Empty Date
	emptyJSONStr := "\"\""
	emptyDt := &Date{}
	err = emptyDt.UnmarshalJSON([]byte(emptyJSONStr))
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %s", err)
	}
	if emptyDt.Valid {
		t.Fatalf("Expected Date to be invalid, but it is valid")
	}

	// Test case 3: Invalid Date
	invalidJSONStr := "\"invalid\""
	invalidDt := &Date{}
	err = invalidDt.UnmarshalJSON([]byte(invalidJSONStr))
	expectedError := "parsing time \"invalid\" as \"2006-01-02\": cannot parse \"invalid\" as \"2006\""
	if err == nil || err.Error() != expectedError {
		t.Errorf("Expected error: %s, but got: %v", expectedError, err)
	}
	if invalidDt.Valid {
		t.Fatalf("Expected Date to be invalid, but it is valid")
	}

	// Test case 4: Valid DateTime
	date2Str := "2023-01-04T15:36:22"
	json2Str := "\"" + date2Str + "\""

	dt2 := &Date{}
	err = dt2.UnmarshalJSON([]byte(json2Str))
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %s", err)
	}

	expected2Date, _ := time.Parse("2006-01-02T15:04:05", date2Str)
	if !dt2.Valid || dt2.Time.Format("2006-01-02") != expected2Date.Format("2006-01-02") {
		t.Errorf("Unexpected result. Expected: %s, Got: %s", expected2Date.Format("2006-01-02"), dt2.Time.Format("2006-01-02"))
	}

	// Test case 5: Null DateTime
	nullJsonData := "null"
	nullDt := &Date{}
	err = nullDt.UnmarshalJSON([]byte(nullJsonData))
	if err != nil {
		t.Fatalf("Failed to unmarshal null JSON: %s", err)
	}
	if nullDt.Valid {
		t.Fatalf("Expected Date to be invalid, but it is valid")
	}
}

// Test MarshalJSON
func TestDateMarshalJSON(t *testing.T) {
	type testJsonModel struct {
		CreationDate Date `json:"CreationDate"`
	}

	// Create test output directory
	outputDir := filepath.Join("test_output", "date")
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Test case 1: Valid Date
	dt := testJsonModel{
		CreationDate: Date{
			Time:  time.Date(2022, time.March, 7, 0, 0, 0, 0, time.UTC),
			Valid: true,
		},
	}
	result, err := json.Marshal(dt)
	if err != nil {
		t.Fatal(err)
	}

	// Write to file
	outputFile := filepath.Join(outputDir, "date_valid.json")
	err = os.WriteFile(outputFile, result, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote valid Date JSON to: %s", outputFile)
	}

	// Test case 2: Invalid Date
	invalidDt := testJsonModel{
		CreationDate: Date{
			Valid: false,
		},
	}
	result, err = json.Marshal(invalidDt)
	if err != nil {
		t.Fatal(err)
	}

	// Write to file
	outputFile = filepath.Join(outputDir, "date_invalid.json")
	err = os.WriteFile(outputFile, result, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote invalid Date JSON to: %s", outputFile)
	}
}

// Test NullDate MarshalJSON
func TestNullDateMarshalJSON(t *testing.T) {
	type testJsonModel struct {
		CreationDate NullDate `json:"CreationDate"`
	}

	// Create test output directory
	outputDir := filepath.Join("test_output", "date")
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Test case 1: Valid NullDate
	dt := testJsonModel{
		CreationDate: NullDate{
			Date: Date{
				Time:  time.Date(2022, time.March, 7, 0, 0, 0, 0, time.UTC),
				Valid: true,
			},
		},
	}
	jsonData, err := json.Marshal(dt)
	if err != nil {
		t.Fatal(err)
	}

	// Write to file
	outputFile := filepath.Join(outputDir, "nulldate_valid.json")
	err = os.WriteFile(outputFile, jsonData, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote valid NullDate JSON to: %s", outputFile)
	}

	// Test case 2: Invalid NullDate
	invalidDt := testJsonModel{
		CreationDate: NullDate{
			Date: Date{
				Valid: false,
			},
		},
	}
	invalidJSONData, err := json.Marshal(invalidDt)
	if err != nil {
		t.Fatal(err)
	}

	// Write to file
	outputFile = filepath.Join(outputDir, "nulldate_invalid.json")
	err = os.WriteFile(outputFile, invalidJSONData, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote invalid NullDate JSON to: %s", outputFile)
	}
}
