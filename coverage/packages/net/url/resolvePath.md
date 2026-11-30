# Independent review of `net/url.resolvePath`

**Verdict: FAITHFUL**

Evidence SHA-256: `a431c3fd43b1eed39e3da9a67703ae1593118c09c69de2c94bed2ee6f920ee3a`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `2d9660eae22f4f49adf78b1913c0458338e1e42bfde777d2d97d6ae5b9028221`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `be5b756fc197110227c0038a43d541727d46f8b3f344ab9306ad73e94293cefd`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `25705dc99a3b40a79f00a8cbba26387da35dfc40ca1e4eaf2b6fe92379e68d65`.

I checked the shared-source changes. The resolvePath model, check and control match the prior reviewed versions. The differential replay passed 400 boundaries and 60,000 samples using seeds 17, 2718 and 65537, and the 11 reviewer fixtures passed.

Previous fingerprint `7b958a2454e3203c53690fbb0eb63434a5a75b040d34891bed855719bb6a060d`

I checked the shared-source changes. The resolvePath model, check and control match the prior reviewed versions. The differential replay passed 400 boundaries and 60,000 samples using seeds 17, 2718 and 65537, and the 11 reviewer fixtures passed.

Previous fingerprint `2e6128a08d64f3e2deec3079180efc089a56709e74951bc8abc77d03726477ca`

I checked the shared-source changes. The resolvePath model, check and control match the prior reviewed versions. The differential replay passed 400 boundaries and 60,000 samples using seeds 17, 2718 and 65537, and the 11 reviewer fixtures passed.

Previous fingerprint `17eb8857578c00939713340dd2fc54f6a9aca0b874c6b863f4a0944b4d81e87c`

I compared the model with pinned Go 1.27.0. The relative-reference branch retains the last slash in the base, and the absolute branch uses the reference alone. The Lean accumulator stores the bytes after the initial slash in reverse. Dropping reversed bytes through the next slash matches truncating Go's buffer at its last separator. The model preserves a trailing slash for a terminal dot or parent component and treats escaped dots and invalid UTF-8 as literal bytes. The model abstracts allocation and backing storage.

Lean proves that absolute references ignore the base, that `/a/b/..` becomes `/a/`, and that two empty inputs yield an empty result. The Go fixture calls the private declaration directly. The differential check compares the full output with a separate component-stack oracle and reruns absolute references with an empty base. The replay passed 400 boundary pairs and 60,000 sampled pairs using seeds 17, 2718 and 65537 on darwin/arm64.

Pinned Go passed all 11 additional fixtures. Appending to the full base failed one fixture. Applying `path.Clean` to the output failed six, including loss of the final slash in `/a/` and collapse of `//a///b`. Decoding escapes before resolving failed one fixture because it treated literal escaped dot components as navigation.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/resolve-path/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
