# v5_excluded

Test code excluded from the v5 test suite. None of this is imported by
live test code; it was moved here so that `go build ./...` / `go vet ./...`
on the remaining tree resolves.

## Why

1. **Gitea-only modules** — these test directories import unistack modules
   whose v5 source exists only on the Gitea instance (unreachable / not
   mirrored to GitHub):
   - `client_mock/`  -> `go.unistack.org/micro-client-mock/v5`
   - `meter_prometheus/` + `wrapper_metrics_prometheus/` -> `go.unistack.org/micro-meter-prometheus/v5`
   - `wrapper_recovery/` -> `go.unistack.org/micro-wrapper-recovery/v5`
   - `wrapper_sql/` -> `go.unistack.org/micro-wrapper-sql/v5`
   - `api/` -> `go.unistack.org/micro-api-handler-rpc/v5`, `micro-api-router-register/v5`, `micro-api-router-static/v5`
     (these repos have no v5 branch on GitHub at all; modules are still `/v3`)

2. **Packages removed from core v5** — these test files import packages
   that do not exist in `go.unistack.org/micro/v5 v5.0.4`:
   - `strays/client_call_options_test.go` -> `client/grpc`, `network/transport/memory`, `register/memory` (package names changed/removed in v5)
   - `strays/store_test.go` -> `store/cache`, `store/cockroach`, `store/file`
   - `strays/unwrap_test.go` -> `logger/unwrap`
   - `wrapper_ratelimiter_juju/` -> `router/register` (not in core v5)

3. **Stale generated code** — `codec/proto/` + `codec/generate.go` were
   generated against v3 `micro/v3/codec.Frame` (a hand-written message whose
   generated Go code referenced `micro/v5/codec` as its go_package). In v5 the
   Frame moved to `go.unistack.org/micro-proto/v5/codec` and nothing imports
   this package, so it was excluded rather than regenerated. The codec's
   `frame_test.go` was repaired in place to test the v5 json codec's top-level
   `codecpb.Frame` special case instead of the v3 nested-field one.
