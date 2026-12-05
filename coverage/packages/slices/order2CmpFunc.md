# Independent review of `slices.order2CmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Order2.lean) · [Comparison](../../../difftest/slices/order2/check.go)

Evidence SHA-256: `ad2f1186c291eec25dcab7f8ade417bbf20ba66b2c106d19db7f3d7511e3b5e7`

## Independent review, 2026-11-28

The comparator receives the later index element first and a negative result switches indices and increments the counter. The comparison observes operand order, overflow and panic without editing data. There are 20,736 boundaries and 60,000 samples. The control rejects reversed operands and checking the counter before the callback. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `4b2d0f560164189963ba28765d57315b17a2a14ebc45ddd7e6b73f1be170ec0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d97e703559c9a7fdef871d31aa8da770cf43f9d258c86aef1c84bc81a9fade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8c0ca48c925ef47a7a92851cd09d16f0c64da09fcaa1add5b8b4631e0653d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc1842b529cfc3b78eda471a8183d19858c952704b0868212d28b7e9af0bc99f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907011b723c73ccdc30f1d610ab0c0a8baacde035c779b5aa478cc2cb7e708bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c04bab706dd95df8d36391d6bb909f0cb66445c11b1bd2268b639542aaaeb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc901c164d7d785c27b3ab8c15e6b5cb340479d95b5268bd1083f8e34751e34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d57c1e4bf65e91fda14a7ff33b557373a8e9f111fd68bfb34f1d5a7a6484c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7916b6edd7e5e134ada6e5a1796bfe5551bd55ea0af9f7b1cc8a12ea7ddef4e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f45d1103270ae7ed76cfd375bc511c4c89bdbbbc4a00cef8846d4b771e1c8336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1043141df798ca8eb7a605a8c0dc3869ce0a739afc051e799893f978386880f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23bd4f140ee243bee218ebf51f1d96cc0d0144c24d6e20ba0b253c7362e7bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f8759eacf249acb8339237401c93654ebbf59e6bb7a25356ad3eb5ab1c9cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4585bf3d57ebe23c5618a632616540bc1a4edcd4726d5afbfa620609fb9084b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcae77e75e9427b00fc901713cb5b7510a537397d61116eb3184e2c80415ef50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31102951fbe200d9d2876a7cad1ca41c62876a392a50e5c1256ab5970c83ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b14c9ae8204ace811168ebe386a717533a941d465891959206890cef8c368d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288c8b9dd471f2f14a14b7aa24fc80f696fa3d2748dde69e8812fa960884797d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562dd4ada489475a02cae585299bad994aa70b98053f694a9b4df5838ed08b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9765bcfa6b6aece87222e21203e968041c8ce2278be4e4586e81eac1d1c3936a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630aebdaaea7f84afd7df15bc06d2d964ffded16e326e5619abefbf4415a68a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4ffd33cb94e0a18d016753553cfa0fdfe30ab615bf578f798e367a34b5266d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b272ec0768e4cdd324fd6913b8b72e7cd95bfa0a32063c454407ae97370d540a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a274a7f0e4eab295621a78323c900376bbf06a8ee2313e2ce641047601ead6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b93b4f02a9041007dbf4066366621733c52509282ba2141ff8f6da97a33b9240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1fbd47553c9b6ebd9cdd8ac378231bb38d39f946a61098265820a88679ea59`.

I checked evidence commit `73b738f` against Go 1.27.0. The two implementations access the supplied values in the strict comparison with `data[b]` first and `data[a]` second. The data stays intact. On inversion the Go helper increments the counter and returns the reversed indices. The Lean model wraps the increment at the native word width and faults on a nil counter only in that branch. The comparator variant calls once, before accessing the counter, and preserves the callback's panic payload. The reviewed model treats the ordered comparison as a supplied relation and the floating executable instantiation matches `cmp.Less`, including NaN ordering and equality of signed zeros.

I ran `go run ./difftest/slices/order2` with pinned Go and compiled Lean, reproducing 20,736 boundaries and 20,000 per seed 17, 2718, and 65537 on darwin/arm64. Seven independent literal fixtures also passed both engines with `go run ./difftest/slices/order2/review`. The fixtures reject reversing the comparator argument order, treating ties as inversions, accessing a nil counter before a typed callback panic, and applying ordinary floating-point less-than to a NaN. A negative comparison from native MaxInt wraps the counter to MinInt while returning the swapped pair. [Independent control](../../../difftest/slices/order2/review/main.go)

The comparison covers legal indices, the native-width counter, and prescribed comparator results or typed panics. Comparator mutation of the input or counter, invalid indices, concurrency, and additional native instantiations are outside the registered domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
