package main

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Glass & Gasoline":  "glass and gasoline",
		"  Paper   Cities ": "paper cities",
		"Nine Lives!!":      "nine lives",
	}
	for in, want := range cases {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRankMatches_TypoStillMatches(t *testing.T) {
	candidates := rankMatches("Paper Citiez")
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	top := candidates[0]
	if top.Work.Title != "Paper Cities" {
		t.Errorf("top match = %q, want %q", top.Work.Title, "Paper Cities")
	}
	if top.Confidence < confidenceThreshold {
		t.Errorf("confidence = %v, want >= %v", top.Confidence, confidenceThreshold)
	}
}

func TestRankMatches_ExactAfterNormalization(t *testing.T) {
	candidates := rankMatches("glass and gasoline")
	if candidates[0].Work.Title != "Glass & Gasoline" || candidates[0].Confidence != 1 {
		t.Errorf("got %+v, want exact match on Glass & Gasoline at confidence 1", candidates[0])
	}
}

func TestRankMatches_UnrelatedTitleLowConfidence(t *testing.T) {
	candidates := rankMatches("Riverbend Acoustic Sessions")
	if candidates[0].Confidence >= confidenceThreshold {
		t.Errorf("expected low confidence for an unrelated title, got %v", candidates[0].Confidence)
	}
}
