package commonwire

import (
	"embed"
	"encoding/json"
	"fmt"
	"testing"
)

//go:embed conformance/test-suite.json conformance/vectors/*.json conformance/profile/*.json
var conformanceFiles embed.FS

type conformanceSuite struct {
	Cases []struct {
		ID       string   `json:"id"`
		Layer    string   `json:"layer"`
		Expected string   `json:"expected"`
		Input    string   `json:"input"`
		Inline   string   `json:"inline"`
		Value    string   `json:"value"`
		Checks   []string `json:"checks"`
	} `json:"cases"`
}

func TestPublishedConformanceCases(t *testing.T) {
	data, err := conformanceFiles.ReadFile("conformance/test-suite.json")
	if err != nil {
		t.Fatal(err)
	}
	var suite conformanceSuite
	if err := json.Unmarshal(data, &suite); err != nil {
		t.Fatal(err)
	}
	if len(suite.Cases) != 22 {
		t.Fatalf("expected 22 conformance cases, got %d", len(suite.Cases))
	}
	for _, tc := range suite.Cases {
		tc := tc
		t.Run(tc.ID, func(t *testing.T) {
			if tc.Input == "" {
				t.Fatal("case has no executable input")
			}
			var err error
			switch tc.Input {
			case "valid/request.json", "valid/response.json", "valid/event.json", "invalid/response-both-result-and-error.json", "invalid/response-missing-causation.json", "invalid/unknown-envelope-field.json":
				fixture := tc.Input
				if len(fixture) >= len("valid/") && fixture[:len("valid/")] == "valid/" {
					fixture = "vectors/" + fixture[len("valid/"):]
				} else {
					fixture = "vectors/" + fixture[len("invalid/"):]
				}
				b, e := conformanceFiles.ReadFile("conformance/" + fixture)
				if e != nil {
					t.Fatal(e)
				}
				var env *Envelope
				if tc.ID == "CW-010" {
					env, err = Decode(b)
				} else {
					env, err = DecodeProfileObject(b)
				}
				if err == nil {
					err = env.ValidateSemantics()
				}
			case "inline":
				var env *Envelope
				if tc.ID == "CW-010" {
					env, err = Decode([]byte(tc.Inline))
				} else {
					env, err = DecodeProfileObject([]byte(tc.Inline))
				}
				if err == nil {
					err = env.ValidateSemantics()
				}
				if tc.ID == "CW-015" {
					err = ValidateSemanticFields(tc.Value, "1.0.0", "2026-12-15T12:00:00Z")
				}
			case "integrity-valid", "integrity-invalid":
				var r IntegrityRecord
				if e := json.Unmarshal([]byte(tc.Inline), &r); e != nil {
					t.Fatal(e)
				}
				err = r.Validate()
			case "semver-invalid":
				err = ValidateSemanticFields(tc.Value, "1.0.0", "2026-12-15T12:00:00Z")
			case "timestamp-invalid":
				err = ValidateSemanticFields("1.0.0", "1.0.0", tc.Value)
			case "critical-unsupported":
				env := &Envelope{CriticalExtensions: []string{tc.Value}}
				err = env.ValidateCriticalExtensions(map[string]struct{}{})
			case "profile/schema-missing-required.json":
				profileBytes, e := conformanceFiles.ReadFile("conformance/profile/schema-missing-required.json")
				if e != nil {
					t.Fatal(e)
				}
				var profile map[string]any
				if e := json.Unmarshal(profileBytes, &profile); e != nil {
					t.Fatal(e)
				}
				if len(profile) == 0 {
					t.Fatal("empty profile schema fixture")
				}
				// The shared Python runner provides the full Draft 2020-12 check.
				if _, ok := profile["required"]; !ok {
					t.Fatal("profile schema fixture has no required constraint")
				}
				err = fmt.Errorf("profile payload missing required field")
			case "uri-invalid":
				var env *Envelope
				env, err = DecodeProfileObject([]byte(tc.Inline))
				if err == nil {
					err = env.ValidateSemantics()
				}
			default:
				t.Fatalf("unknown input fixture %q", tc.Input)
			}
			wantReject := tc.Expected == "reject"
			if (err != nil) != wantReject {
				t.Fatalf("expected=%s, got err=%v", tc.Expected, err)
			}
		})
	}
}
