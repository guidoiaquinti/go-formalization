# Independent review of `encoding/xml.Decoder.savedOffset`

**Verdict: FAITHFUL**

Evidence SHA-256: `44da0f4488ada4c7faee528f5b1b820bcee4506673366208ab8f122102f3aa58`

The pinned method reads the unread saved-buffer length and subtracts one when the pending byte is nonnegative. The kernel proof fixes both branches and the nil cases. The native control distinguishes negative pending state from NUL and checks that an empty saved buffer with pushback returns minus one. Lean rejected omitting the subtraction. The shared comparison passed 50,014 profiles, including 14 fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The saved buffer is represented by stored length and consumed prefix with consumed ≤ length. The model represents nil dereference by a panic outcome and does not model buffer contents or panic message text.

[Model](../../../../lean/GoLean/Encoding/Xml/DecoderPosition.lean) · [Comparison](../../../../difftest/encoding/xml/decoder-position/check.go) · [Reviewer control](../../../../difftest/encoding/xml/decoder-position-review/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Decoder.savedOffset
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
