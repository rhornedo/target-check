package engine

import (
	"encoding/json"
	"slices"
	"testing"
)

func codes(r Review) []string {
	var result []string
	for _, i := range r.Issues {
		result = append(result, i.Code)
	}
	return result
}
func TestNumbers(t *testing.T) {
	for _, test := range []struct {
		a, b string
		same bool
	}{
		{"The discount is 9.5% for 2.", "2 personnes, 9,5 % de réduction.", true},
		{"1, 3, 3", "1, 3", false}, {"−12", "12", false}, {"34%", "34", false}, {"15.4", "15.5", false},
	} {
		if slices.Equal(numbers(test.a), numbers(test.b)) != test.same {
			t.Errorf("mismatch: %s vs %s", test.a, test.b)
		}
	}
}
func TestLimitsAndOverlaps(t *testing.T) {
	r, e := Check(nil, []Cue{{100, 4100, "<i>À bientôt.</i>"}, {200, 300, "École\nligne\n3"}, {800, 2900, "third"}}, Options{Width: 10})
	if e != nil || !slices.Equal(codes(r), []string{"overlap", "lines", "speed", "overlap"}) {
		t.Fatal(r, e)
	}
}
func TestTwoFiles(t *testing.T) {
	src := []Cue{{0, 3000, "The ferry leaves at 10."}, {4100, 6000, "See you!"}}
	sub := []Cue{{0, 3000, "El barco sale a las 11."}}
	r, e := Check(src, sub, Options{})
	if e != nil || !slices.Equal(codes(r), []string{"numbers", "missing"}) {
		t.Fatal(r, e)
	}
}
func TestBridge(t *testing.T) {
	b, _ := json.Marshal(Request{Action: "open", TargetRaw: "1\n00:00:01,000 --> 00:00:02,000\nHello!\n"})
	var res Response
	if json.Unmarshal([]byte(Handle(string(b))), &res) != nil || res.Report == nil || len(res.Target) != 1 {
		t.Fatal(res)
	}
	for _, s := range []string{"!", "{}", `{"action":"check","target":[]}`, `{"action":"open","targetRaw":"malformed"}`} {
		var failure Response
		if json.Unmarshal([]byte(Handle(s)), &failure) != nil || failure.Error == "" {
			t.Error("expected an error for", s)
		}
	}
}
