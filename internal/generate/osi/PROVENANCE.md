# OSI contract provenance

Vendored from https://github.com/open-semantic-interchange/OSI (Apache-2.0)
at commit `056b5aadc555c0af123af26720324e940a7ee92d` (2026-06-26).

- `osi-schema.json` ← `core-spec/osi-schema.json` (embedded into the binary; the SSOT copy)
- `../testdata/tpcds_semantic_model.yaml` ← `examples/tpcds_semantic_model.yaml` (reference golden sample)

OSI is pre-1.0 (`version` const `0.2.0.dev0`). Upgrading the pin is a deliberate
contract change: re-download both files, re-run golden tests, review the diff.
