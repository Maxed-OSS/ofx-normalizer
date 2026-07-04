# ofx-normalizer (ofxnorm) for agents

Machine interface for the `ofxnorm` CLI. Deterministic, byte-for-byte
reproducible, no runtime dependencies.

## Command

```
ofxnorm [--format auto|ofx|csv] [--pretty=false] [--invert-amounts]
        [--json-errors] [file|-]
```

- Reads stdin when no file (or `-`) is given. Format auto-detects from
  extension/content; force with `--format`.
- Build it: `go install github.com/maxed-oss/ofx-normalizer/cmd/ofxnorm@latest`
  (Go 1.22+), or `go build -o ofxnorm ./cmd/ofxnorm`.

## Input

Raw OFX/QFX (SGML 1.x or XML 2.x) or CSV bank export on stdin or a file.

## Output (stdout, JSON, schema_version "1.0")

```json
{
  "schema_version": "1.0",
  "source_format": "ofx",
  "account": {"id": "0000123456789", "type": "CHECKING", "routing_number": "121000248"},
  "transactions": [
    {"date": "2024-01-05", "amount": "-42.00", "currency": "USD",
     "direction": "debit", "description": "COFFEE SHOP", "type": "DEBIT", "id": "202401050001"}
  ]
}
```

- `amount` is a signed decimal string (debits negative); `direction` is
  `debit` or `credit`; `date` is `YYYY-MM-DD`; `id` is the OFX `FITID` when present.

## Errors

With `--json-errors`, a failure prints a JSON envelope to **stderr**:

```json
{"ok": false, "error": {"type": "parse_error", "message": "could not detect input format; pass --format ofx or --format csv"}}
```

## Exit codes (stable)

| code | meaning |
|---|---|
| 0 | success |
| 1 | parse or input error |
| 2 | flag/usage error |

## Backs the MCP tool

`normalize_ofx` in [maxed-mcp](https://github.com/maxed-oss/maxed-mcp), which
pipes `content` to `ofxnorm --pretty=false -`.
