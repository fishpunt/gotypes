package datetime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNullDateTimeMarshalJSON(t *testing.T) {
	type testJsonModel struct {
		CreationDate NullDateTime `json:"CreationDate"`
	}

	// Create test output directory
	outputDir := filepath.Join("test_output", "datetime")
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Test case 1: Valid NullDateTime
	dt := testJsonModel{
		CreationDate: NullDateTime{
			DateTime: DateTime{
				Time:  time.Date(2022, time.March, 7, 0, 0, 0, 0, time.UTC),
				Valid: true,
			},
		},
	}
	expectedJSON := `{"CreationDate":"` + dt.CreationDate.Time.Format(defaultDatetimeLayout) + `"}`
	jsonData, err := json.Marshal(dt)
	if err != nil {
		t.Fatal(err)
	}
	if string(jsonData) != expectedJSON {
		t.Errorf("Expected JSON: %s, but got: %s", expectedJSON, string(jsonData))
	}

	// Write to file
	outputFile := filepath.Join(outputDir, "nulldatetime_valid.json")
	err = os.WriteFile(outputFile, jsonData, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote valid NullDateTime JSON to: %s", outputFile)
	}

	// Test case 2: Invalid NullDateTime
	invalidDt := testJsonModel{
		CreationDate: NullDateTime{
			DateTime: DateTime{
				Valid: false,
			},
		},
	}
	expectedNullJSON := `{"CreationDate":null}`
	invalidJSONData, err := json.Marshal(invalidDt)
	if err != nil {
		t.Fatal(err)
	}
	if string(invalidJSONData) != expectedNullJSON {
		t.Errorf("Expected JSON: %s, but got: %s", expectedNullJSON, string(invalidJSONData))
	}

	// Write to file
	outputFile = filepath.Join(outputDir, "nulldatetime_invalid.json")
	err = os.WriteFile(outputFile, invalidJSONData, 0644)
	if err != nil {
		t.Errorf("Failed to write JSON to file: %v", err)
	} else {
		t.Logf("Wrote invalid NullDateTime JSON to: %s", outputFile)
	}
}

func TestNullDateTimeString(t *testing.T) {
	// Test case 1: Valid NullDateTime
	dt := NullDateTime{
		DateTime: DateTime{
			Time:  time.Date(2022, time.March, 7, 0, 0, 0, 0, time.UTC),
			Valid: true,
		},
	}
	result := dt.String()
	if result == "" || result == "null" {
		t.Errorf("Expected formatted datetime string, but got: %s", result)
	}

	// Test case 2: Invalid NullDateTime
	invalidDt := NullDateTime{
		DateTime: DateTime{
			Valid: false,
		},
	}
	result = invalidDt.String()
	if result != "null" {
		t.Errorf("Expected 'null', but got: %s", result)
	}
}
