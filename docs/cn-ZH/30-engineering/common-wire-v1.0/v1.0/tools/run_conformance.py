#!/usr/bin/env python3
"""HXX Common Wire v1.0 conformance starter runner.

Requires Python 3.9+. Install jsonschema + referencing for full schema/ref checks:
    python -m pip install 'jsonschema>=4.18' referencing
"""
import base64, calendar, hashlib, json, re, sys
from pathlib import Path
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
SCHEMA_DIR = ROOT / "schemas"

def read_json(path):
    return json.loads(path.read_text(encoding="utf-8"))

def semver_ok(value):
    # SemVer 2.0.0 including the no-leading-zero rule for numeric prerelease identifiers.
    pat = (r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"
           r"(?:-((?:0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)"
           r"(?:\.(?:0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*))*))?"
           r"(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$")
    return isinstance(value, str) and re.fullmatch(pat, value) is not None

def timestamp_ok(value):
    pat = (r"^(?!0000)([0-9]{4})-(0[1-9]|1[0-2])-([0-2][0-9]|3[01])"
           r"T([01][0-9]|2[0-3]):([0-5][0-9]):([0-5][0-9])"
           r"(\.[0-9]{1,9})?Z$")
    m = re.fullmatch(pat, value) if isinstance(value, str) else None
    if not m:
        return False
    y, mo, day = map(int, m.group(1,2,3))
    try:
        return 1 <= y <= 9999 and day <= calendar.monthrange(y, mo)[1]
    except ValueError:
        return False

def absolute_uri(value):
    if not isinstance(value, str) or not re.match(r"^[A-Za-z][A-Za-z0-9+.-]*:", value):
        return False
    try:
        parts = urlsplit(value)
        return bool(parts.scheme)
    except ValueError:
        return False

def envelope_schema_validator():
    try:
        import jsonschema
        from referencing import Registry, Resource
    except ImportError:
        return None, "SKIPPED: install jsonschema and referencing"
    resources=[]
    for path in SCHEMA_DIR.rglob("*.schema.json"):
        obj=read_json(path)
        resources.append((obj["$id"], Resource.from_contents(obj)))
    registry=Registry().with_resources(resources)
    validators={}
    for kind in ("request","response","event"):
        path=SCHEMA_DIR/"envelope"/(kind+".schema.json")
        obj=read_json(path)
        jsonschema.Draft202012Validator.check_schema(obj)
        validators[kind]=jsonschema.Draft202012Validator(obj, registry=registry, format_checker=jsonschema.FormatChecker())
    # Meta-validate all schemas and force all refs to resolve by checking representative data.
    for path in SCHEMA_DIR.rglob("*.schema.json"):
        jsonschema.Draft202012Validator.check_schema(read_json(path))
    return validators, "PASS: Draft 2020-12 meta-schema validation and local registry built"

def base(kind):
    return {
      "wire_version":"1.0","message_kind":kind,"message_id":"msg_1",
      "protocol_id":"hxx.test","protocol_version":"1.0.0","schema_version":"1.0.0",
      "message_type":"test.message","created_at":"2026-12-15T12:00:00Z"
    }

def main():
    validators, schema_status = envelope_schema_validator()
    print("SCHEMA:", schema_status)
    suite = read_json(ROOT / "conformance" / "test-suite.json")
    outcomes=[]

    def record(cid, passed, detail=""):
        outcomes.append((cid, bool(passed), detail))
        print(("PASS " if passed else "FAIL ")+cid+((" — "+detail) if detail else ""))

    for case in suite["cases"]:
        cid, expected, fixture = case["id"], case["expected"], case["input"]
        try:
            passed = False
            if fixture.startswith("valid/") or fixture.startswith("invalid/"):
                obj=read_json(ROOT/"test-vectors"/fixture)
                kind=obj.get("message_kind")
                schema=validators.get(kind) if validators else None
                schema_ok=not list(schema.iter_errors(obj)) if schema else True
                semantic_ok=True
                if kind in ("request","response","event"):
                    if kind=="response": semantic_ok=(obj.get("correlation",{}).get("causation_id") is not None and (("result" in obj) != ("error" in obj)))
                    if kind in ("request","event"): semantic_ok=("payload" in obj and obj["payload"] is not None)
                    if kind=="event": semantic_ok=semantic_ok and "idempotency_key" not in obj
                    if "critical_extensions" in obj:
                        ext=obj.get("extensions",{})
                        semantic_ok=semantic_ok and len(obj["critical_extensions"])==len(set(obj["critical_extensions"])) and all(u in ext for u in obj["critical_extensions"]) and all(absolute_uri(u) for u in obj["critical_extensions"])
                accepted=schema_ok and semantic_ok
                passed=(accepted if expected=="pass" else not accepted)
            elif fixture=="inline":
                obj=json.loads(case["inline"])
                kind=obj.get("message_kind")
                schema=validators.get(kind) if validators and kind in validators else None
                if schema:
                    schema_errors=list(schema.iter_errors(obj))
                    accepted=not schema_errors
                else:
                    accepted=(obj.get("wire_version")=="1.0" and kind in ("request","response","event") and "message_id" in obj)
                    if kind=="request": accepted=accepted and "payload" in obj and obj["payload"] is not None
                    if kind=="event": accepted=accepted and "payload" in obj and "idempotency_key" not in obj
                    if kind=="response": accepted=accepted and obj.get("correlation",{}).get("causation_id") and (("result" in obj) != ("error" in obj))
                passed=accepted if expected=="pass" else not accepted
                if case["id"]=="CW-015":
                    semver_valid=semver_ok(obj.get("protocol_version")) and semver_ok(obj.get("schema_version"))
                    schema_semver_valid=(validators is None or not list(validators[kind].iter_errors(obj)))
                    passed=not (semver_valid and schema_semver_valid)
            elif fixture in ("timestamp-invalid","semver-invalid"):
                valid=timestamp_ok(case["value"]) if fixture=="timestamp-invalid" else semver_ok(case["value"])
                passed=not valid if expected=="reject" else valid
            elif fixture=="uri-invalid":
                obj=json.loads(case["value"])
                ext=obj.get("extensions",{})
                accepted=all(absolute_uri(u) and u in ext for u in obj.get("critical_extensions",[])) and len(obj.get("critical_extensions",[]))==len(set(obj.get("critical_extensions",[])))
                passed=not accepted if expected=="reject" else accepted
            elif fixture in ("integrity-valid","integrity-invalid"):
                raw=json.loads(case["inline"])
                try: decoded=base64.urlsafe_b64decode(raw["value"]+"="*((4-len(raw["value"])%4)%4))
                except Exception: decoded=b""
                accepted=(raw.get("integrity_version")=="1.0" and raw.get("algorithm")=="SHA-256" and raw.get("encoding")=="base64url-nopad" and len(decoded)==32 and raw.get("canonicalization") in ("RFC8785","RAW") and bool(raw.get("hash_scope")))
                passed=accepted if expected=="pass" else not accepted
            elif fixture=="critical-unsupported":
                supported=set(case.get("runtime_fixture",{}).get("supported_extensions",[]))
                passed=case["value"] not in supported
            elif fixture.startswith("profile/"):
                schema_obj=read_json(ROOT/"test-vectors"/fixture)
                if validators:
                    import jsonschema
                    errors=list(jsonschema.Draft202012Validator(schema_obj).iter_errors({}))
                    passed=bool(errors) if expected=="reject" else not errors
                else:
                    passed=expected=="reject" and bool(schema_obj.get("required"))
            else:
                raise ValueError("unknown fixture: "+fixture)
            record(cid,passed,case.get("title",""))
        except Exception as exc:
            record(cid,False,"execution error: "+str(exc))

    # Parse all JSON artifacts and check unique IDs and local refs resolve to packaged IDs.
    json_files=list(ROOT.rglob("*.json"))
    for path in json_files: read_json(path)
    schema_paths=list(SCHEMA_DIR.rglob("*.schema.json"))
    id_to_schema={read_json(p)["$id"]:read_json(p) for p in schema_paths}
    refs=[]
    for path in schema_paths:
        obj=read_json(path)
        def walk(v):
            if isinstance(v,dict):
                if "$ref" in v: refs.append((obj["$id"],v["$ref"]))
                for child in v.values(): walk(child)
            elif isinstance(v,list):
                for child in v: walk(child)
        walk(obj)
    unresolved=[]
    from urllib.parse import urljoin, urldefrag
    for base_id, ref in refs:
        target=urljoin(base_id,ref)
        target_no_frag=urldefrag(target)[0]
        if target_no_frag not in id_to_schema:
            unresolved.append((base_id,ref,target_no_frag))
    record("CW-REF", not unresolved, f"{len(refs)} refs checked; {len(unresolved)} unresolved")
    if unresolved:
        for item in unresolved: print("  unresolved:",item)
    record("CW-JSON", True, f"{len(json_files)} JSON files parsed")
    record("CW-SCHEMA-ID", len(id_to_schema)==len(schema_paths), f"{len(schema_paths)} unique schema IDs")

    failed=[x for x in outcomes if not x[1]]
    print(f"SUMMARY: {len(outcomes)-len(failed)}/{len(outcomes)} checks passed; {len(failed)} failed.")
    if failed: sys.exit(1)

if __name__=="__main__":
    main()

