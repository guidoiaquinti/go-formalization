# Independent review of `go/doc.reader.fileExports`

**Verdict: FAITHFUL**

Evidence SHA-256: `77e61855fa9db7b518a375dc52de053761e84a9ee8debf66bb2aeb8b99f50645`

The pinned loop writes retained declarations in order and commits the new length after the loop. The destination index never exceeds the current source index. The general theorem proves the stable retained prefix, untouched backing suffix, and original length with completed writes on delegated panic.

The exact replay passed 60,012 profiles on Go 1.27.0 darwin/arm64, including 12 boundaries and 20,000 each from PCG seeds 17, 2718, and 65537 on stream 0. The independent native control checked repeated declaration identity, backing reuse, spare capacity, nil and empty inputs, and the original length on panic. It rejected replacement backing and eager shrink. Nested filtering side effects and panic payloads remain outside scope.
