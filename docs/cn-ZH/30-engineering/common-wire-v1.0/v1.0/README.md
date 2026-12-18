# HXX Network Common Wire v1.0 Engineering Package

**状态：** 工程评审包；不构成生产互操作认证。

本目录包含 Common Wire v1.0 规范、Draft 2020-12 Schema、测试向量、符合性目录、校验工具和 SHA-256 清单。主规范在 `specification/common-wire-v1.0.md`。

## 验证

```bash
python tools/run_conformance.py
python tools/run_crypto_vectors.py
```

Conformance 结构校验依赖 Python 3 与 `jsonschema`/`referencing`。完整 JCS/密码学交叉验证还需要 Node.js、`cryptography`、`rfc8785`、PyNaCl/libsodium；OpenSSL Ed25519 检查为可选项，需 OpenSSL 1.1.1 或更高版本。所有 Schema 引用必须从本地包解析，验证时不得访问网络。

## 测试范围与限制

Conformance 清单包含 22 个基线案例。Rev3 评审记录另外报告了结构/语义检查与密码学向量执行结果，见 `reports/`。这些结果来自本地验证工具和测试夹具，不是生产部署认证。JCS 使用 Node/V8 与 Python `rfc8785` 对共享向量进行双实现交叉验证；Ed25519 使用 `cryptography` 与 PyNaCl/libsodium 对 RFC 向量交叉验证（本机 OpenSSL 1.1.0h 不支持该检查，runner 会跳过）。SHA-256 域分离和 Envelope 签名输入方案仍是提案，不能当作已批准强制规则。RFC 8032 Ed25519 样例也不等于唯一获准的生产签名算法。

## 校验和

`SHA256SUMS.txt` 对本目录下发布制品计算 SHA-256；变更任一制品后必须重新生成并验证清单。

## Go reference package

The Go Common Wire implementation is under `src/pkg/commonwire/v1/`. `Decode` is strict for Common Wire envelope fields; `DecodeProfileObject` delegates profile-owned fields to the caller-selected Profile Schema. Both reject invalid UTF-8, duplicate object keys and trailing top-level values. Its schema files are generated copies for `go:embed`; the canonical schema source remains this package. Run `python src/tools/sync-commonwire-schemas.py` after changing schemas. Go structural validation is delegated to an injected Draft 2020-12 validator configured with the embedded offline registry. The v1 baseline defines no global envelope byte-size limit; transport/profile boundaries must apply their own limits.
