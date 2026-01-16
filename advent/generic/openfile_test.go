package generic

import (
	"reflect"
	"testing"
)

func TestFileError(t *testing.T) {
	_, err := ReadFile("")
	if err == nil {
		t.Errorf("Expected error, got none")
	}
}

func TestFileValid(t *testing.T) {
	text, err := ReadFile("testfile.txt")
	if err != nil {
		t.Error(err)
	}
	want := []string{"foo", "bar"}
	if !reflect.DeepEqual(text, want) {
		t.Errorf("Got %v expected %v", text, want)
	}
}
