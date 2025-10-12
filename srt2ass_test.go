// Copyright (c) 2025 WJQSERVER

package srt2ass

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseSrtTime(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected time.Duration
		hasError bool
	}{
		{"Valid Time", "01:02:03,456", time.Hour + 2*time.Minute + 3*time.Second + 456*time.Millisecond, false},
		{"Invalid Format", "01:02:03", 0, true},
		{"Invalid Hour", "a:02:03,456", 0, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d, err := parseSrtTime(tc.input)
			if (err != nil) != tc.hasError {
				t.Errorf("Expected error: %v, got: %v", tc.hasError, err)
			}
			if d != tc.expected {
				t.Errorf("Expected duration %v, got %v", tc.expected, d)
			}
		})
	}
}

func TestFormatAssTime(t *testing.T) {
	d := time.Hour + 2*time.Minute + 3*time.Second + 450*time.Millisecond
	expected := "1:02:03.45"
	result := formatAssTime(d)
	if result != expected {
		t.Errorf("Expected time string '%s', got '%s'", expected, result)
	}
}

func TestConvert(t *testing.T) {
	srtContent := `1
00:00:01,000 --> 00:00:02,000
Hello, world.

2
00:00:03,500 --> 00:00:05,000
This is a test.
This is a second line.

bad block
This should be skipped.

3
00:00:06,000 --> 00:00:07,000
Final line.
`

	expectedAssDialogue := `Dialogue: 0,0:00:01.00,0:00:02.00,Main,,0,0,0,,Hello, world.
Dialogue: 0,0:00:03.50,0:00:05.00,Main,,0,0,0,,This is a test.\NThis is a second line.
Dialogue: 0,0:00:06.00,0:00:07.00,Main,,0,0,0,,Final line.
`

	source := strings.NewReader(srtContent)
	var dest bytes.Buffer

	errors := Convert(source, &dest)

	// 检查错误
	if len(errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(errors))
		for _, err := range errors {
			t.Log(err)
		}
	} else {
		if !strings.Contains(errors[0].Error(), "expected block number") {
			t.Errorf("Expected 'expected block number' error, got: %s", errors[0].Error())
		}
	}

	// 检查输出
	result := dest.String()
	if !strings.HasSuffix(result, expectedAssDialogue) {
		t.Errorf("Generated ASS dialogue does not match expected.\nExpected suffix:\n%s\nGot:\n%s", expectedAssDialogue, result)
	}

	if !strings.HasPrefix(result, "[Script Info]") {
		t.Errorf("Generated ASS is missing header.")
	}
}

func TestConvert_NoTrailingNewline(t *testing.T) {
	srtContent := `1
00:00:01,000 --> 00:00:02,000
Hello`

	source := strings.NewReader(srtContent)
	var dest bytes.Buffer

	errors := Convert(source, &dest)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}

	expectedDialogue := "Dialogue: 0,0:00:01.00,0:00:02.00,Main,,0,0,0,,Hello\n"
	if !strings.HasSuffix(dest.String(), expectedDialogue) {
		t.Errorf("Generated ASS dialogue does not match expected.\nExpected suffix:\n%s\nGot:\n%s", expectedDialogue, dest.String())
	}
}

func TestConvert_EmptyInput(t *testing.T) {
	source := strings.NewReader("")
	var dest bytes.Buffer

	errors := Convert(source, &dest)

	if len(errors) != 0 {
		t.Errorf("Expected 0 errors for empty input, got %d", len(errors))
	}

	if !strings.HasPrefix(dest.String(), "[Script Info]") {
		t.Errorf("Generated ASS is missing header for empty input.")
	}
	if !strings.HasSuffix(dest.String(), "[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n") {
		t.Errorf("Generated ASS has incorrect content for empty input.")
	}
}

func TestConvert_FromFile(t *testing.T) {
	// 使用 "os" 和 "io/ioutil" 包来读取文件
	// 在 Go 1.16 及更高版本中, ioutil.ReadFile 已被弃用, 应使用 os.ReadFile
	// 为保持兼容性, 我们这里假设可以使用 os.ReadFile
	// 注意: 在真实环境中需要导入 "os" 和 "bytes" 包
	sampleSrt, err := os.ReadFile("testdata/sample.srt")
	if err != nil {
		t.Fatalf("Failed to read sample.srt: %v", err)
	}

	expectedAss, err := os.ReadFile("testdata/expected.ass")
	if err != nil {
		t.Fatalf("Failed to read expected.ass: %v", err)
	}

	source := bytes.NewReader(sampleSrt)
	var dest bytes.Buffer

	errors := Convert(source, &dest)

	// 检查在 sample.srt 中我们期望有一个解析错误
	if len(errors) != 1 {
		t.Errorf("Expected 1 error from sample.srt, got %d", len(errors))
	}

	got := strings.TrimSpace(dest.String())
	expected := strings.TrimSpace(string(expectedAss))

	if got != expected {
		t.Errorf("Conversion result from file does not match expected.ass.\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}

func TestConvert_WithBOM(t *testing.T) {
	sampleSrt, err := os.ReadFile("testdata/sample_with_bom.srt")
	if err != nil {
		t.Fatalf("Failed to read sample_with_bom.srt: %v", err)
	}

	expectedAss, err := os.ReadFile("testdata/expected.ass")
	if err != nil {
		t.Fatalf("Failed to read expected.ass: %v", err)
	}

	source := bytes.NewReader(sampleSrt)
	var dest bytes.Buffer

	errors := Convert(source, &dest)

	if len(errors) != 1 {
		t.Errorf("Expected 1 error from sample_with_bom.srt, got %d", len(errors))
	}

	got := strings.TrimSpace(dest.String())
	expected := strings.TrimSpace(string(expectedAss))

	if got != expected {
		t.Errorf("Conversion result from bom file does not match expected.ass.\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}

func TestConvertFromProducer(t *testing.T) {
	producer := func(writer io.Writer) error {
		srtContent := `1
00:00:01,000 --> 00:00:02,000
Hello from producer.

invalid
block

2
00:00:03,000 --> 00:00:04,000
Bye from producer.
`
		_, err := io.WriteString(writer, srtContent)
		if err != nil {
			return fmt.Errorf("producer failed: %w", err)
		}
		return nil
	}

	var dest bytes.Buffer
	parseErrors, producerError := ConvertFromProducer(producer, &dest)

	if producerError != nil {
		t.Errorf("Expected no producer error, got: %v", producerError)
	}

	if len(parseErrors) != 1 {
		t.Errorf("Expected 1 parse error, got %d", len(parseErrors))
	}

	expectedDialogue := `Dialogue: 0,0:00:01.00,0:00:02.00,Main,,0,0,0,,Hello from producer.
Dialogue: 0,0:00:03.00,0:00:04.00,Main,,0,0,0,,Bye from producer.
`
	if !strings.HasSuffix(strings.TrimSpace(dest.String()), strings.TrimSpace(expectedDialogue)) {
		t.Errorf("Generated ASS dialogue does not match expected.\nExpected suffix:\n%s\nGot:\n%s", expectedDialogue, dest.String())
	}
}