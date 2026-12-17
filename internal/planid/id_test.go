package planid_test

// Unit tests of plan ID parsing (design.md Decision 3; tasks.md 2.2).

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

// Scenario: A pasted plan ID with spaces and upper case is checked
func TestParseIDForgivesWhiteSpaceAndUpperCase(t *testing.T) {
	for _, s := range []string{"555:0123456789abcdef", " 555:0123456789ABCDEF \n", "\t555:0123456789AbCdEf\r\n", " 555:0123456789abcdef "} {
		id, err := planid.ParseID(s)
		if err != nil {
			t.Errorf("%q: %v", s, err)
			continue
		}
		if id.Run != "555" || id.Hash != "0123456789abcdef" || id.String() != "555:0123456789abcdef" {
			t.Errorf("%q: %+v", s, id)
		}
	}
}

// Scenario: Not a plan ID
func TestParseIDRefusesWhatIsNotAPlanID(t *testing.T) {
	for _, s := range []string{
		"", "yes please", "555", "555:0123", "555:0123456789abcdeg", "abc:0123456789abcdef",
		":555:0123456789abcdef", "555:0123456789abcdef0", "0555:0123456789abcdef", "0:0123456789abcdef",
		"123456789012345678901:0123456789abcdef", "555 :0123456789abcdef", "555-0123456789abcdef", "555:0123456789abcde",
	} {
		if id, err := planid.ParseID(s); err == nil {
			t.Errorf("%q accepted as %+v", s, id)
		}
	}
	if _, err := planid.ParseID("12345678901234567890:0123456789abcdef"); err != nil {
		t.Errorf("a 20-digit run number refused: %v", err)
	}
}

// Scenario: Not a plan ID
func TestParseIDMessage(t *testing.T) {
	_, err := planid.ParseID("yes please")
	want := `"yes please" is not a plan ID: a plan ID is <run number>:<16 hex digits>, as the Plan run's page shows it`
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %s", err, want)
	}
}

// Scenario: A plan ID can't add lines to the log
func TestParseIDMessageIsOneLineAndCut(t *testing.T) {
	_, err := planid.ParseID("x\n::warning::injected")
	if err == nil || strings.Contains(err.Error(), "\n") || !strings.HasPrefix(err.Error(), `"x\n::warning::injected" is not`) {
		t.Fatalf("%v", err)
	}
	_, err = planid.ParseID(strings.Repeat("ab", 100))
	value, _, _ := strings.Cut(err.Error(), " is not a plan ID")
	if len(value) != 80 {
		t.Fatalf("quoted value %q has %d characters, want 80", value, len(value))
	}
}
