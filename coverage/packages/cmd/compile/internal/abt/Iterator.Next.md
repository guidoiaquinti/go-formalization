# Independent review of `cmd/compile/internal/abt.Iterator.Next`

**Verdict: FAITHFUL**

Pinned Next returns and consumes the next key and opaque payload. Exhausted calls return the sentinel and nil. The model splits off the first remaining entry. The fixtures reject failure to advance on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `7f18b158a359c216e1ecb5efc4b7235617ce11ca45a96108b5374294c9fe80c0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4aebbbf80add9bbdbae1c211e024baf68ddf08e7b7ab40d8594a4a817b67af70`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b6608f6191e3a268354e6f8035b89f6fc519fd94c1efecb7cda21ca4b7dfa591`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c8b27b2ff694b0981563bec032f8a7dc0181ac94f5f815892f81ace6d3c6932`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `36f71422cf3b8a9deed7de14803ad5e3709f62d45837a3bf8d82448f31013dbe`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f48693947c4f71f1696fd4a4c20ba2172bbe06e84912403bb4ef39e0a09b0d8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fdd371cc8d28a2e9f159106bc82222498c8155719d777ff8af41bf3a752c01cd`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `90a78cafc366a75486bb7f8cdfcbad18b77958503ce5b01859af1739faace816`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c77f2de24aa014c6e89a01ffa2e8bb082a94356d3a75ae40e206986a6b65d54b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `30eac15d60682167cde50d2fe76f790a9c80461f8688b8f88df437e992240812`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ec996330bac74b40529ea37914fd1f55881a1d1eca475af25835bdf45f76a3dc`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `90528f6c39fd28b18f2556a9b9280ae4f9e4dde3654239deb20909123a47f44e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8dae2d3dc4f49a0d113f34d6e3a1f079a3fcf46a48ce19b360af7bcc527836c2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f004d3eb480429f1bb35f958859e79da25ecec7616a2a0320bc11e228aca56b5`.

Go advances the cursor and returns the reached key and payload. At exhaustion it returns the fixed sentinel and nil. The list model checks both transitions.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5f4705c4e9110be26c774311a18998a03273f8055c84db81083c7c26c27d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1c2a03a5a822003d58ca365414773b91cb244266ce797f3cb50af593005942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a3ec4e13136492bac59d6bad66c883f998e96d3e3b50645c0d8e8831bb9f986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923e638d3e8ded2ea775e573db43ded8a70d75bd36520df444986d516f9a7dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a2290fa10b92e78f9908f8a5d2f46becc59469406034309d057d16e645280d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97aa57797e9bfdbe1580f33c69b31041cb07a0df75e0c04b9643c85eccaf52ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddfbab4a48bf90f33367376b2ae9e13dcaf72afdb0dbadac9943aaa57c113b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6347126121042c4c9ac492b5869d480c31cde3a156b87d0ac747c546c80c290`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1fa700ae584648a7f078f353bdd18587b56215e097557ae8666849b04608551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f627163e50e83f8ce0a0571d3c69b664b808644e694dd3a8836732fea0b7b98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b6bbaaf580db1f437df39135239c1a582c9e1f22ea013b6b1767cf1c56fb7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa093cf2f0ca84636a644d13eddab8d0e7fdc45a7112ab2b733689f16e2af3d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b16004e359d68c5bcb8c4932b1d2991d3eeaddc8b08117c238841c10072177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b66062ec419d368cd078b17d908eca6dbb6e50716de5f026a96c841007133ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc0f283aeb211cf4b9d2dc6b80bffd7d99a340eca715f93eee6c2aeb8b3db35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24411b446491a974fb1132217eef42770c7881b1b9fff5edbf83b86f4bb813d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10672e09b9ce690b53f0a48cb9e828e5106f58837264b477bb5e6f27e8bbdb1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b562e3d929bbdafda29957d6a3bc454e88c1b68e459c8c1990ab2d397ae5f60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae0666a94e22706522b490cd9d9c7b75c4b6cc486187bde4c7f4b5cd2e06752b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1656578d1a3d99e440210b3d52cc49473b892f0ca29c1c9a163948cd22027ba5`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
