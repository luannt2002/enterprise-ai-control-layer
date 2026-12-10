---
trigger: always_on
description: EAIS Clean-Room Architecture, SOLID/Big-O invariants, 350-line SRP ceiling, 100% English naming, and deterministic gate enforcement.
---

# EAIS Engineering & Architecture Rules

Follow these non-negotiable invariants on every change in `enterprise-ai-control-layer`. Keep this rule thin — deterministic enforcement lives in the automated gates below.

## 1. Canonical 7-Layer Topology (Zero Drift)
- Reference [repo_structure_blueprint.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/repo_structure_blueprint.md) before adding or moving files.
- Layers: `core/` (immutable kernel & S0–S10 orchestrator) · `data/` (ingestion/normalization/entity/truth) · `intelligence/` (intent/router/rag/models) · `reliability/` (S9 validation) · `execution/` (commands/reports) · `platform/` + `db/migrations/` (PostgreSQL RLS) · `observability/` (traces/sanitize) · `cmd/` (`eais`, `chatbridge`).
- Pure domain logic (`core/contracts`, `core/decimal`, `core/policy`, `intelligence/router`, `data/sourceoftruth`) MUST NOT import concrete infra (`pgx`, `net/http` servers, file-format drivers). Depend on consumer-defined interfaces (DIP).

## 2. Hard Size, Style & Naming Ceilings
- **Production `.go` files:** strictly `<= 350` lines (current repo count `> 350` is **0**). Split by SRP before a file crosses 350 lines; keep functions focused (`< 40` lines).
- **100% English identifiers & filenames:** All directories, `.go` files, `*_test.go` files, types, functions, variables, and `Test*` names MUST be idiomatic English. Vietnamese is permitted **only** in user-facing messages/errors and Vietnamese tenant YAML packs/fixtures.
- **Zero comment slop:** Do NOT add explanatory/historical/issue-ID comments. Only compiler directives (`//go:build`, `//go:embed`) are allowed. Encode constraints in types, names, and tests.
- **Zero 1-line pass-through wrappers, dead code, or legacy type aliases.**

## 3. Correctness, SOLID & Big-O Invariants
- **Illegal States Unrepresentable:** Use typed enums (`ExecutionMode`, `RouteKind`, `Outcome`, `ScopeKind`, `ValueKind`), validated constructors, and synchronized mutators (e.g., always use `Policy.SetRole()` — never mutate `Policy.Roles` directly after `Compile()`).
- **OCP via Strategy/Registry:** Replace multi-branch `switch`/`if-else` dispatch with registries/tables (`valueValidators`, `routeExecutors`, `gatewayFactories`, `heldAllowedDecisions`, `ReaderRegistry`).
- **Precompile Hot-Path Lookups (`O(1)` / `O(log n)`):** Compile lookup maps, `*big.Rat` factors/bounds, and `strings.NewReplacer` instances at init/load time. Avoid nested `O(n²)` scans, per-call `NFC()` on already-NFC text, and `strings.Split` allocations in hot paths.
- **Dev/Prod Parity:** Maintain ONE single production code path; environment differences belong strictly in ENV/config.
- **Tenant Isolation:** Never add `TenantID` fields to client request structs (`AskRequest`, etc.); always read tenant from authenticated `contracts.Principal` / `contracts.TenantFrom(ctx)`.

## 4. Mandatory Verification Gates (Run Before Every Commit)
```bash
go vet ./...
go test -count=1 .
go test -count=1 ./<modified-packages>/...
```
All 4 root gates MUST stay 100% green:
- `slop_gate_test.go` (0 comment slop, 100% English filenames & `Test*` names across all 10 repo roots)
- `architecture_test.go` (no tenant/domain literals in shared code, no tenant field on request types)
- `identity_gate_test.go` (EAIS identity only)
- `vendor_gate_test.go` (no vendor names in code)
