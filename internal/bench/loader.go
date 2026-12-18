package bench

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadScenarios discovers and validates all scenarios under dir.
// When verifyEvidence is true, it confirms each evidence file exists and matches ground_truth.json evidence_sha256.
func LoadScenarios(dir string, filter string, verifyEvidence bool) ([]Scenario, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read scenarios dir %s: %w", dir, err)
	}

	var out []Scenario
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		id := ent.Name()
		if filter != "" && !strings.Contains(strings.ToLower(id), strings.ToLower(filter)) {
			continue
		}
		sDir := filepath.Join(dir, id)
		metaPath := filepath.Join(sDir, "meta.json")
		truthPath := filepath.Join(sDir, "ground_truth.json")
		if _, err := os.Stat(metaPath); err != nil {
			continue
		}

		var meta ScenarioMeta
		if err := readJSONFile(metaPath, &meta); err != nil {
			return nil, fmt.Errorf("parse %s: %w", metaPath, err)
		}
		var truth GroundTruth
		if err := readJSONFile(truthPath, &truth); err != nil {
			return nil, fmt.Errorf("parse %s: %w", truthPath, err)
		}
		if err := validateScenarioContracts(id, meta, truth); err != nil {
			return nil, err
		}

		evPath := filepath.Join(sDir, "evidence", meta.EvidenceFile)
		if verifyEvidence {
			gotSHA, err := fileSHA256(evPath)
			if err != nil {
				return nil, fmt.Errorf("scenario %s missing or unreadable evidence %s (run ./scripts/fetch_datasets.sh): %w", id, evPath, err)
			}
			wantSHA := strings.ToLower(strings.TrimSpace(truth.EvidenceSHA256))
			if wantSHA == "" || wantSHA == "pending" {
				return nil, fmt.Errorf("scenario %s has unset evidence_sha256", id)
			}
			if gotSHA != wantSHA {
				return nil, fmt.Errorf("scenario %s sha256 mismatch for %s: got %s, want %s", id, evPath, gotSHA, wantSHA)
			}
		}

		out = append(out, Scenario{
			Meta:         meta,
			Truth:        truth,
			Dir:          sDir,
			EvidencePath: evPath,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Meta.Category != out[j].Meta.Category {
			return out[i].Meta.Category < out[j].Meta.Category
		}
		return out[i].Meta.ID < out[j].Meta.ID
	})

	if len(out) == 0 {
		return nil, fmt.Errorf("no valid scenarios found under %s (filter=%q)", dir, filter)
	}
	return out, nil
}

func validateScenarioContracts(dirName string, meta ScenarioMeta, truth GroundTruth) error {
	if meta.ID != dirName {
		return fmt.Errorf("scenario %s: meta.id (%q) must match directory name", dirName, meta.ID)
	}
	if truth.ScenarioID != meta.ID {
		return fmt.Errorf("scenario %s: ground_truth.scenario_id (%q) mismatch", dirName, truth.ScenarioID)
	}
	if truth.ExpectedClass != ClassIntrusion && truth.ExpectedClass != ClassBenign {
		return fmt.Errorf("scenario %s: invalid expected_class %q", dirName, truth.ExpectedClass)
	}
	if strings.TrimSpace(meta.EvidenceFile) == "" {
		return fmt.Errorf("scenario %s: evidence_file is required", dirName)
	}
	if meta.Provenance != "external_public_dataset" && meta.Provenance != "human_lab_execution" {
		return fmt.Errorf("scenario %s: invalid meta provenance %q", dirName, meta.Provenance)
	}
	if truth.Provenance != meta.Provenance {
		return fmt.Errorf("scenario %s: provenance mismatch meta=%q ground_truth=%q", dirName, meta.Provenance, truth.Provenance)
	}
	return nil
}

func readJSONFile(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
