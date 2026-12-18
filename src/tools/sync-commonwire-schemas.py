from pathlib import Path
import shutil

root = Path(__file__).resolve().parents[2]
source = root / "docs" / "cn-ZH" / "30-engineering" / "common-wire-v1.0" / "v1.0" / "schemas"
target = Path(__file__).resolve().parents[1] / "pkg" / "commonwire" / "v1" / "schemas"
if not source.is_dir():
    raise SystemExit(f"canonical schemas not found: {source}")
if target.exists():
    shutil.rmtree(target)
shutil.copytree(source, target)

package = target.parent
canonical = source.parent
# Test fixtures are copied for go:embed so `go test` works from an isolated SDK checkout.
conformance_target = package / "conformance"
if conformance_target.exists():
    shutil.rmtree(conformance_target)
(conformance_target / "vectors").mkdir(parents=True)
(conformance_target / "profile").mkdir(parents=True)
shutil.copy2(canonical / "conformance" / "test-suite.json", conformance_target / "test-suite.json")
for folder in ("valid", "invalid"):
    for fixture in (canonical / "test-vectors" / folder).glob("*.json"):
        shutil.copy2(fixture, conformance_target / "vectors" / fixture.name)
for fixture in (canonical / "test-vectors" / "profile").glob("*.json"):
    shutil.copy2(fixture, conformance_target / "profile" / fixture.name)
print(f"synced {sum(1 for p in target.rglob('*.schema.json'))} canonical schemas and {sum(1 for p in conformance_target.rglob('*.json'))} conformance fixtures")
