# Independent review of `net/url.Values.Add`

**Verdict: FAITHFUL**

Evidence SHA-256: `3bdf30e948f98c9eb5c7aca5b4bb0d914a92545b1094937c9e948ef560a6572f`

Append keeps the previous values in order. The repeated-value fixture rejects replacing them with the new value.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 61,350 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 6 fixed Go and Lean fixtures and rejected 7 mutations.

Previous fingerprint `e7efb9153dd87fdb59f16ff3baf320ef710714482c25cdabccdc927fdb871797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afef8d47f7128c0474a2ecad82f997487f59bf557577c6b61a98de8417814170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9425b68aea9a6ed76989e176c0fd5b7ee9155322ea2b9c3d6702995d68271df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f132977e12a33e6bdffb055e39a9144d642e3187f1625cf0aa9fab416f5e9422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c728e635daa9d6d6a4c85c5abc76bdda30ed1a4669ffc35c5f211f21616311ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae85b6b9d132d40ea02e30c1ce3aa4e925bf4cfb132a663c049aac5e98b362b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c61fff15ef1021ee1b5a7b177e880124b65063d51625ed543ba48f14c5a42ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c0562cd09c8d9600245b4beba0fa195f3fa44f464d2592a271e476c51502ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ab8fc2936ad343075ee02c4262b138348916ee14a74b2abf6cc996c61aed838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510a450b489ce9da15ef0643c5220accbf403a4294d2335fa972363d922a4aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33f6336a1b32ee91cd5766e2300a52d69cef3a9dbdafb6fd2d306f5c16935839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5f106333f810171f713598f2e9edcedf1991c06149f355006c1101c23e4d43f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee21924ecadfffb5c23b96d6f9e54aa3d1440b2c62e8da93f9c0645858b24caf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `773b66513f8464b0daf08e39f03574bf6c8ef97342a0e6ad61f132255b194743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423a4751ffcf349d1c727ceb382e25f6e757f09d0742b42d0a1bae9b32ae18a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca422c01f561467d63f76351bbec3151e7012af345179d0101823bed00d1c57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5901fcbe1082a668999cbe620cc0b2cc371d85afec3329065e438d76f2789fec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610e57abbac7a6075ac15701fcb051fcf58e694c5b73e62786586d6d6660b67f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c709d67df678f045b73384471cb71e7520dfbe14ae8fff7ac39c3af66942909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e06858e1383332320747efc61386d8adce854711b8bd278b826455871e9d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cef9de0c0cf31914a40e9cb2464b9e351f5a72c18082e1e88297f1ddc1366ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d4e9054c23dcc0d09071843fd7bfa86a31a42329cacee5e67ea9cc2ee12b9de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4674e93d8caaa3da80dc77e819b355ca2c288dc74d9c03c7710b668033805dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5168e370151de4cf79ec57c7002543146c8e60c73d827f9bafe32125c843d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81f67c1bcf1cca7533c2bcf23eb05c62843e57b07a071df2186214dacdd5ab36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78fe234a1505053f71fba74f7d01e37e60b633ec7c63012e276a6f74ed74ab11`.

Reviewed author commit `91920d8` against pinned Go 1.27.0 `src/net/url/url.go:914–916`. Appends a value at the end of the existing list and panics on a nil map. Case-distinct neighbors stay intact.

Six independent literal fixtures passed against native Go and compiled Lean. Prepending the value changed one fixture. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/values/review` from the repository root.

The author replay passed 1,350 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Scope is sequential finite maps with unique raw keys and feasible allocations. Capacity, concurrent access, and arbitrary external alias-state modeling remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
