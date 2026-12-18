package commonwire

import "testing"

func TestSemverPrereleaseNumericIdentifiers(t *testing.T) {
	valid := []string{"1.0.0", "1.2.3-alpha.1", "1.2.3+build.7"}
	for _, value := range valid {
		if !semverPattern.MatchString(value) {
			t.Errorf("expected SemVer %q to be accepted", value)
		}
	}
	invalid := []string{"01.0.0", "1.0.0-alpha.01", "1.0", "1.0.0-"}
	for _, value := range invalid {
		if semverPattern.MatchString(value) {
			t.Errorf("expected SemVer %q to be rejected", value)
		}
	}
}

func TestTimestampAllowsTrailingFractionalZeroes(t *testing.T) {
	if err := validateTimestamp("2026-12-15T12:00:00.100Z"); err != nil {
		t.Fatal(err)
	}
	if err := validateTimestamp("0000-12-15T12:00:00Z"); err == nil {
		t.Fatal("year 0000 must be rejected")
	}
}
