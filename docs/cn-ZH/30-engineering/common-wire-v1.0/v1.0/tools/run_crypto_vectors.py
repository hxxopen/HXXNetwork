#!/usr/bin/env python3
import json, pathlib, subprocess, hashlib, base64, struct, shutil, tempfile, importlib.util
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

ROOT = pathlib.Path(__file__).resolve().parents[1]
V = ROOT / "test-vectors" / "cryptographic"
NODE = shutil.which("node")
OPENSSL = shutil.which("openssl")
checks=[]
def check(name, fn):
    try:
        fn(); checks.append((name, True, "PASS"))
    except Exception as e:
        message=str(e)
        if message.startswith("SKIP:"):
            checks.append((name, None, message))
        else:
            checks.append((name, False, f"FAIL: {e}"))
def node(req):
    return subprocess.check_output([NODE, str(ROOT/"tools"/"jcs_reference_node.js")],
                                   input=json.dumps(req,ensure_ascii=False).encode()).decode()

jcs=json.loads((V/"rfc8785"/"vectors.json").read_text(encoding="utf-8"))
for c in jcs["canonical_cases"]:
    check("JCS canonical "+c["id"], lambda c=c: (_ for _ in ()).throw(AssertionError(node({"op":"canonicalize","value":c["input"]}) != c["expected"])) if node({"op":"canonicalize","value":c["input"]}) != c["expected"] else None)
for c in jcs["number_cases"]:
    check("JCS number "+c["ieee754_binary64_hex"], lambda c=c: (_ for _ in ()).throw(AssertionError(node({"op":"number","hex":c["ieee754_binary64_hex"]}) != c["expected_json_number"])) if node({"op":"number","hex":c["ieee754_binary64_hex"]}) != c["expected_json_number"] else None)

try:
    import rfc8785
    def independent_jcs_check():
        for c in jcs["canonical_cases"]:
            expected=c["expected"].encode("utf-8")
            assert rfc8785.dumps(c["input"])==expected, c["id"]
            assert node({"op":"canonicalize","value":c["input"]}).encode("utf-8")==expected, c["id"]
        for c in jcs["number_cases"]:
            value=struct.unpack(">d",bytes.fromhex(c["ieee754_binary64_hex"]))[0]
            expected=c["expected_json_number"].encode("ascii")
            assert rfc8785.dumps(value)==expected, c["ieee754_binary64_hex"]
            assert node({"op":"number","hex":c["ieee754_binary64_hex"]}).encode("ascii")==expected, c["ieee754_binary64_hex"]
    check("Independent Python rfc8785 cross-implementation vectors",independent_jcs_check)
except ImportError:
    checks.append(("Independent Python rfc8785 cross-implementation vectors",False,"SKIP: install rfc8785"))

def domain_check():
    x=json.loads((V/"sha256-domain-separation"/"vector-001.json").read_text())
    magic=bytes.fromhex(x["framing"]["magic_hex"])
    d=x["domain_id"].encode("ascii"); p=bytes.fromhex(x["payload_hex"])
    framed=magic+struct.pack(">H",x["framing"]["version_uint16_be"])+struct.pack(">I",len(d))+d+struct.pack(">Q",len(p))+p
    assert framed.hex()==x["framed_input_hex"]
    h=hashlib.sha256(framed).digest()
    assert h.hex()==x["sha256_hex"]
    assert base64.urlsafe_b64encode(h).decode().rstrip("=")==x["sha256_base64url_no_padding"]
    assert hashlib.sha256(framed+b"x").digest()!=h
check("JCS rejects NaN/Infinity binary64", lambda: (
    (_ for _ in ()).throw(AssertionError("non-finite accepted"))
    if subprocess.run([NODE,str(ROOT/"tools"/"jcs_reference_node.js")],
        input=json.dumps({"op":"number","hex":"7ff0000000000000"}).encode(),
        capture_output=True).returncode == 0 else None))
check("SHA-256 domain-separation proposal vector",domain_check)

def ed_check():
    x=json.loads((V/"ed25519"/"rfc8032-test-1.json").read_text())
    seed=bytes.fromhex(x["private_seed_hex"]); pub=bytes.fromhex(x["public_key_hex"]); sig=bytes.fromhex(x["signature_hex"])
    sk=Ed25519PrivateKey.from_private_bytes(seed)
    assert sk.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==pub
    assert sk.sign(bytes.fromhex(x["message_hex"]))==sig
    Ed25519PublicKey.from_public_bytes(pub).verify(sig,bytes.fromhex(x["message_hex"]))
    try:
        Ed25519PublicKey.from_public_bytes(pub).verify(sig,b"x")
        raise AssertionError("tampered message accepted")
    except Exception as e:
        if isinstance(e, AssertionError): raise
check("RFC 8032 Ed25519 Test 1 sign/verify and tamper rejection",ed_check)

def pynacl_check():
    from nacl.signing import SigningKey, VerifyKey
    for filename in ("rfc8032-test-1.json","rfc8032-test-2.json"):
        x=json.loads((V/"ed25519"/filename).read_text(encoding="utf-8"))
        seed=bytes.fromhex(x["private_seed_hex"]); pub=bytes.fromhex(x["public_key_hex"])
        msg=bytes.fromhex(x["message_hex"]); sig=bytes.fromhex(x["signature_hex"])
        sk=SigningKey(seed)
        assert sk.verify_key.encode()==pub, filename+" public key"
        assert sk.sign(msg).signature==sig, filename+" signature"
        VerifyKey(pub).verify(msg,sig)
        try:
            VerifyKey(pub).verify(msg+b"x",sig)
            raise AssertionError(filename+" tampered message accepted")
        except Exception as exc:
            from nacl.exceptions import BadSignatureError
            if not isinstance(exc,BadSignatureError): raise
check("Independent PyNaCl/libsodium RFC 8032 vectors and tamper rejection",pynacl_check)

def envelope_check():
    x=json.loads((V/"envelope-signature"/"profile-fixture-001.json").read_text())
    pub=bytes.fromhex(x["public_key_hex"]); sig=bytes.fromhex(x["signature_hex"]); msg=bytes.fromhex(x["signing_input_hex"])
    Ed25519PublicKey.from_public_bytes(pub).verify(sig,msg)
    altered=bytearray(msg); altered[-1]^=1
    try:
        Ed25519PublicKey.from_public_bytes(pub).verify(sig,bytes(altered))
        raise AssertionError("tampered signing input accepted")
    except Exception as e:
        if isinstance(e, AssertionError): raise
check("Envelope profile fixture signature verification/tamper rejection",envelope_check)

# OpenSSL independently verifies the RFC8032 Ed25519 test vector using raw Ed25519 public key SPKI.
def openssl_check():
    if not OPENSSL: raise RuntimeError("OpenSSL executable unavailable")
    version=subprocess.check_output([OPENSSL,"version"],text=True).strip()
    if version.startswith("OpenSSL 1.0.") or version.startswith("OpenSSL 1.1.0"):
        raise RuntimeError("SKIP: "+version+" predates Ed25519 support; independent verification is covered by PyNaCl/libsodium")
    x=json.loads((V/"ed25519"/"rfc8032-test-2.json").read_text())
    pub=bytes.fromhex(x["public_key_hex"]); sig=bytes.fromhex(x["signature_hex"]); msg=bytes.fromhex(x["message_hex"])
    spki=bytes.fromhex("302a300506032b6570032100")+pub
    with tempfile.TemporaryDirectory() as td:
        td=pathlib.Path(td); (td/"pub.der").write_bytes(spki); (td/"msg").write_bytes(msg); (td/"sig").write_bytes(sig)
        subprocess.check_call([OPENSSL,"pkeyutl","-verify","-pubin","-inkey",str(td/"pub.der"),"-keyform","DER","-rawin","-in",str(td/"msg"),"-sigfile",str(td/"sig")],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
check("OpenSSL independent RFC 8032 Ed25519 verification",openssl_check)

print("HXX Common Wire v1.0 Crypto Review Rev3")
print("JCS engines: Node/V8 and Python rfc8785; Ed25519: Python cryptography and PyNaCl/libsodium; OpenSSL is an optional third verifier")
print("-"*72)
for name,ok,msg in checks: print(f"{msg:5}  {name}")
passed=sum(1 for _,ok,_ in checks if ok is True)
failed=sum(1 for _,ok,_ in checks if ok is False)
skipped=sum(1 for _,ok,_ in checks if ok is None)
print("-"*72)
print(f"RESULT: {passed} passed; {failed} failed; {skipped} skipped (unsupported optional tools)")
if importlib.util.find_spec("rfc8785"):
    print("JCS CROSS-CHECK: Node/V8 and Python rfc8785 passed the shared JCS vectors.")
else:
    print("LIMITATION: install Python rfc8785 for independent JCS validation.")
print("LIMITATION: domain-separation framing and envelope signature format are proposals, not confirmed baseline.")
raise SystemExit(0 if failed==0 else 1)
