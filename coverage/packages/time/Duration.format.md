# Independent review of `time.Duration.format`

**Verdict: FAITHFUL**

The source writes the units, fraction, digits and sign backward into a fixed 32-byte array. The resulting prefix outside the written suffix is untouched, and the offset counts bytes. Nil raises a runtime nil-pointer failure on the first write. The theorem states the exact bytes and retained prefix for zero.

The author scope covers signed int64 durations and fixed-size or nil format buffers. The Lean model summarizes backward intermediate writes by their final suffix and abstracts the nil failure classification. Allocation and panic diagnostics are outside scope. The scoped Lean axiom audit passed.

Pinned Go 1.27.0 and Lean passed 254 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Fourteen independent literal controls passed, including both signed endpoints, mixed-unit boundaries and nonuniform buffer prefixes. Substituting Greek mu for the micro sign disagrees on 4 rows, retaining full precision after a decimal point disagrees on 3, and clearing the prefix disagrees on all 12 nonnil buffer rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationText.lean) · [Comparison](../../../difftest/time/duration-text/check.go)

Evidence SHA-256: `9c5ef608c689cd9ed1bf590b883760706fc94323cb2298fa9438968e882e2d31`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823391d990b0c2080c102aedc206e886b9a468789911b119131a64a90cbbebdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416aeb80ad03ff2720728e230de05172afc7e38d1dbba10dc033b4fa953eb108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f0a8cf9a98ac134f5eac3c64fadbb5efba790b3c53ce089f92a0a1be641c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfedbdb0938090777fd0cf406db4288d4aa8af90b0adbdd633fa2e28c5aa1aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc7748fa42e9ca793dd498cc803eefd07d2a3df77066fd15d7ea0a90736a839d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7629ff84b62b71ea34c53502a4c6e79205acec51b802c206fceb7738f666ab9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f07dfcc3acdb2d8c4f598b376cef5c77e308989a2b539e5713eeb1c6e18db849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab77c24c5a02f815255421df40731a2f01d3af3fc0033bc8e893a7018482da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `076ca35ed4be457d05d7c310eb3b9ea237596e0f3f545cf5bad206caea16ba88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e55edef3bfaf6c543d359f446c376ebb3d467c7ec90f0d2a06e7f0a770d9861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3ee2e05eb226dafedcc6d2c49954b00aeec6638204efacb55855e5a30ff55d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712c79337823253916d97765c6475463fb935e45cbdd95f962917739bf300922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc1c844d129d66c16789aec443e948bc9181a6fa0c93d4d5b9960d180d54336b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fdb6f5b26eaa9b92fe316b367167c9c7fa34856691b4e63b9d809739c8cc308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f6a196f2f2ac99fca95309a8777c19771004d9c21eef691013ff00a2fccfb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `365e343df3f948d297a884e7c67dd8c0ec468fc9da77221ed35e1618764fd6c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8baa900e147e61b76634c3f44032f3776da53cfebd7d4d207cd092be0cf43c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d474a2a1d6e58840dae7bfcbf6876b8cc9103796412759c207fc7d2578b9f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dae0475a7fa3f7ab418daf62fa09e8ae9f93c7bf719ebaf5e5faedc4b2eb4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d2481922914b3d837ddd054c195f2060bd112ee7721de98bfea5ba3b94353f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3930fb17fffa70624cf73323541f501e8cebef5ef81dd009cc3c17e87191c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ce9a145ab6433cbf23c9efe29c495eb75f21562d5f5112d40cd9da2b6c94ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe27ae3cb084ccd13b98cc839ce941e1f69fcf2db3f6cd5f0b36c88a08b20035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb0d480ac05c4c390a538257e7624c26a44e04875cea8a66fe1ebb20363f8b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2d6f3dd87e110dd0c0330e7d8a0e18ccea6e902584a8f417c04e79a04e7cbe`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The private method writes backward into the 32-byte array and returns the suffix offset. Paired fixtures checked exact UTF-8 text and rejected clearing the prefix outside the suffix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 254 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `acdd6bdaa00c2c219947bfe14484acd2cdeea37be320f76485ce42fbc9f3027b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
