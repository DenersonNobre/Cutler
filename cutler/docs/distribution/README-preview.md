# Cutler Search Preview

**Preview:** `v0.1.0-rc.1`. This private source bundle contains an experimental local search CLI, not the complete Cutler server described by the product proposal.

## Requirements

- Go 1.24 or newer.
- No external Go modules are required.

## Build and use

From the extracted bundle root:

```powershell
Push-Location cutler
go test ./...
go build ./...
go run ./cmd/cutler-search -repo .. -query "contexto local" -group product_docs -json
Pop-Location
```

The CLI searches only the allowlisted product documents in `product_docs`. It does not call a model, use a hosted service, or evaluate generated answers.

## Scope and rights

This preview is provided privately to the current collaborators of the Cutleria repository. All rights are reserved. No public distribution or open-source license is granted by this preview. The included architecture documents describe a proposal and do not imply that the full product has been implemented.
