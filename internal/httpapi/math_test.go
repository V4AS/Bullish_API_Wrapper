package httpapi

import "testing"

func TestSumStrings(t *testing.T) {
	got := sumStrings("0.1", "0.02")
	if got != "0.12" {
		t.Fatalf("sumStrings expected 0.12 got %s", got)
	}
}

func TestDivideStrings(t *testing.T) {
	got := divideStrings("10", "4", 4)
	if got != "2.5" {
		t.Fatalf("divideStrings expected 2.5 got %s", got)
	}
}

func TestMapPositionSide(t *testing.T) {
	if mapPositionSide("BUY") != "LONG" {
		t.Fatalf("BUY should map to LONG")
	}
	if mapPositionSide("SELL") != "SHORT" {
		t.Fatalf("SELL should map to SHORT")
	}
	if mapPositionSide("UNKNOWN") != "BOTH" {
		t.Fatalf("UNKNOWN should map to BOTH")
	}
}
