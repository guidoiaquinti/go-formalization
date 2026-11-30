# Independent review of `math/big.Int.Lsh`

**Verdict: FAITHFUL**

The source shifts the magnitude and restores its sign for nonzero results. The theorem checks zero shift. Controls include a 64-bit left shift of a multiword positive magnitude and negative input shifts.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `a66053777dd530381b1376ac66f520e9a9b105b3ee57071639560f7c8b6ba2ce`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `989ef47667b02776c2bb811751b7c983588d344b7d066795ab04efc576dd5522`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `65c7b9769f990dffa53d46331f29c43257f97335361f315f98e95d94325aec7c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `121715b425f5d7445ad42f7aede5b35ddd7aa7cd3b582cd0f6c36b716362b5db`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e27c6853f01e94e27b95d9136225902bafd05ba0a499a83d95e3da5ccafdadf7`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `8f49381ca70b3b0da827fcf02666a452106d3ef6b727b0387a9e54965ab35ced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c96aa8290c6d75414c58fcbc8ccc9774ca721d94cef3d8eceba670990c1495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5913a9b1697cf51e1c46cfabe85b3482f18fc52ff601930be4ddce0de8b3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60345de0d9b17a570a3421903602b28788a41e3f80d691aefc281645c7e654e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5bf87329e198c1a267eb27c997766cb9d447536c851506488cb1f29a0d6a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2322ec9005af7ed92ea75c39bb29a66634515537b495fcd649f1edee667fa9ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfeb81b2636fd381ad3ff2ecdb5b1fd964366bd2bb11be6e946edcc2eab6f1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `147d9517bc4624612bd3e0eaebcf5014ef8943c9bbdc748bd964ea4949386000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f9b60fc7787d768a7ecbddebc493931389c9b59537adb2e841304d273c6f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37fdeab0d958f8984d6f841b3a2aff458a5e56de750650015ebc633fd3c9544f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd1aea4c635b1eba40dc46cc3461e3701e141e1370352796cb996b24a44f6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4aa0bf1483b502edf20c6fa44d8a6bfc4935c691285babcd2b92a7d3b456b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c366e08caa4fa5abcd14835c7a2287f313f8c71547f13020d3aa5e045100bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3940fba7a8f0882dbf2e42f2274fe485f3ae44a2cabc73f5123cbf565c72c32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b43188093d7ce75433720f81e961fa502744b6336e830b541501f887c22c9866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec469be9011c556e8ffaf6eb7ff7b85a42653051fe929b73724de4e158cb676c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3b417e3e731cee74fafedc0286d3bb9c4534f201eb6814c3203c27a303c536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43264435cd51065a87a54704f247751f46fe44ee89e26027e9a237294d59212e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ff466817c8c4f811dd5f86264ee450d035fc7296ab8ffd6603a5874edeaf3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253c166b36e753d5102359860e369d6d1d078c4ec56468ac81e87f566c7c55b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7887883db95c5044022873b29a133091f92c7e65bc5491225055d15b0a80093c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fcf99680eaa0fd04cf07d163d013ca126dbace98e5a8d0ee1dba16706dd3e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7607ebf26bd20c27233aedf22f085a827c64ef4edf1fd21841e186a2e6a9bea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9260ca80712797dc9603f86710b980e9945aeaedfe645dd0a778725d863d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ce2eed94a0e5ba0d5791659aa178486369e26f94856b2613a952b868104af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f2f8bfb3c65302768035e1f9eb1b347f341e653e165997dc335127215b5c9d`.
