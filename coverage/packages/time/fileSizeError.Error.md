# Independent review of `time.fileSizeError.Error`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `3caba447d73918a67a379902dbb000a66e56367a95a1249ed5005c3fefa0d65a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e26ab876161cd1d3c71607dce3aec7c0490bc72b2b61648d77d1ec18aa109567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839192a16f3e56d03f705fdbe2e236abf3dfacc1e7d62d61337029be47d5bbd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6490936c47c101a872dfeedf2d6dcafb8dcce71fafb457258f9f93e6bd6aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800ed502370f203fcec7b67a232d4929963be89681c98dad4b6a3e0874fd5c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ecfe806b96357f7c635ae4f0801f8d9f9261e44e812cbf6cdbe934844a0664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7fbde38ed54c690f2c09fbae927ce8040ce5e1ed4693b998302679ffda880b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f36ad883b348aa09185aee4459afdeec1181c3f695a2261236d6884ff3f8a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad021e1653aa15a745ac5a2578a61906803591410ac93dc8b3b20e02bcc80a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067940f68899b86615917e6c5bd33881c1929488487b4395f047b1a1d176a550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e97e6dea870dab3bd5cf74b28f7c3e675c3277009e19f9c760856d9ab6f4b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24df266d43b750a150f7afd2d2358b475ff5053b7715a63b5d40cb789fe00c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24bcd0c1d2a393b626a108e6f480442d82ef45ef41ffba20f60c1975bd7fe068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6789a7426e1e8080bf942278ac96fc7b142b5d447b832ec906650153ea275aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c5290e5fb64dc49c9ad41025bc52b4a073b7f59245eced268abb4b8628727bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb5bab8ca1d99e0614a4800063a0e05a305e8f6512c77984052b6a53b748b6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb73e24a84f4bc6fe25989a18727be9d15ace13c631b8ffb4ffe70d91b6d569d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c908ae5178582ed7801cc9daa0db084981a930b90061e1da6563e9654dc1999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9083539dc7c5a04c0b06960d5bc59ef5f4f3f49f4b8b03327f4b91a300f1c58c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89a900c77f6657c3a8ada62159af07a2056175cf2b247a4d073164fef62e1e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6f11cfe4b9d10dec7833a086e80e5c6569d2b8d7ccd8aecce766231d29fa5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0452a5520bae6d19f055258cf1a75129cda62b87dbd02b9c10db7d60fe531728`.

Formats the size error while preserving the raw filename bytes. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `b91d829a8d14d16ddeb27cbb3c08c4b80016f94f37f682cd3835a3f1953a00a2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model preserves the raw filename in the exact size diagnostic. Omitting the filename disagreed with all four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b32fddbaa700b5c6a5a358f3acf1d36c415d1483b9b5640071547521262dafc0`.
