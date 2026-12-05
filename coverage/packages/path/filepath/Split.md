# Independent review of `path/filepath.Split`

**Verdict: FAITHFUL**

## Current revalidation

The proof reconstructs the original byte sequence by concatenating the two outputs. The fixtures distinguish the final separator from the volume boundary. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `963f4ff30b4c04ea7f7b8ac83b07097e09737623b53c0efe7cc247416201430b`

Previous evidence digest `484c44a768a4e61effde64456362cd13813132564563ebc342474ebad2555d6c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `880365fd75cd48d37a9bc578bae9563e108d0d839d852911b358d71706cb04f4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6a0605ef70641eef0c120d02433f31c691c228e66898a7024a525c88e25c50d1`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `55dd86ae09b1118691c5a4b505a758c97a100ef5c581cbecd400ac131a7bbd46`.

## Independent review, 2026-11-28

Go bounds its backward scan by the normalized volume length but slices the original path, preserving all raw bytes. Lean calculates the maximum of that bound and the final separator position. Its theorem reconstructs the input, with specific drive and UNC cases. The comparison checked 528 boundaries and 60,000 seeded paths plus modeled Windows cases. A volume-blind split failed seven profile controls.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `d079cd014953e55cff6ef3bb6a8e5ab533a291344e1bcad488ef9bcd76aaee21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0966ed2ce7c71f7c28ff52016de69b60b3c6c937a73008784b59b3c29ade929b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177e240a00c429db83923788fd40895563b94ab61a6ba28999f494d42dcd5eeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c4a5d2814c8bda1473f00f7cb39256dac5ad9b13372f21aaddd74ad5c94a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0225aacfa514cb640d8c45999e572d309cabb2ced6f0d7ce8c2281776ca218fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0efd5a15cba3bf3043aa4a45c012484f7b60a0a557d871b6f8a191a254d63b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab9044c2466ab6c92d69042fbdc2702e42a7d058cd92694a9018eda03fb56f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54c434fcfa8af27548872772e043ada3604823dd7e491db774233a2e78c9239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6b63ce4529804a67029cedee822197cd1721299232e677b1d4d44e5865c716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72ed90e38ed5a60921e287e9dc330a465110cb25c13eb19bb00c104063d017e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ccb812a8ccc719a2c526995fd6ee73f448d4bf45c6e6ef4b75e178aa34f700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `babbb94ab7ee430590075b4497ada454497a2bc902b0a9856ba8854d12185e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351a2c535fa834d084f7b36c2e325ea58e711e533dfcfe1335255790163e8629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ad0fe46a4ea20bc4b76bebf0dfdc2b0cb0b0a7d0833a9d747b33e773087a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5657a611e959c55cb7c3bccfcfdd8aeffb7c7bbc674be51ddafe6446db1428b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565cece345ca537be05d21e79626a3ada5a64afd564e53cf21d6ed62d9a49e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29cb771bce48b7a0d8ca62373c4da70da91d9f39c581dfe24048a3ea1011e767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e5380c020a40e5173cff3cfa7034886bf53058fd2d36bfd1c626c6a216da35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898b26d6f6c2fea6edbbae88059d98c8a6af89397f4e8bdeef395bc3013871d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34cffff7c9f60e365269c0739173f85c79d275762f543cfb5f5e5615e5c472d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `514ad9427b03bef11434cb9b58c4d57b3cabc17c7aedc8be66b6b8b4e6ecd4ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3432c53a61533c398a913ccd637fc0ced01fff67a92b86b9e3f4406a1fb71eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd10364895885ba920c9d19a35162a57adc640914a0720558bf7644fde51ffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c8b8490e1927d214eb1d8c7f3836a083ed86ea689203199773e4650bcb9c7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6a704160d66a2a1ac5c6f0d8c6951df857f25be1e707b85da01087940668ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32eb0b696390f540d03c647cb83c0af08e7382d4a09b46f8f02530a23650062a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f00a644edbdaeb0b9611f0a035887dfa3f95eb46e76e886004f204e1d76e096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21bfb2c60cc90ea3cbd08ec0bb19812117869ee86162d2ad253687202ee393e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14665d717c2bdf0d831a22e7b3b779c9a351491b4d9d4caff591c26cecc7a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80abc5c0bdc73486b701b515c909e6291fe8a6e76d3c268716070fedb72059f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e3504a228525df786403bc32e74614cd3d7056d1f31cb284fef22283bda1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426e9a304fc3cc08cf3f6617982755097cfa3594ea00a71d89b806d0b42daf20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb6a2b143fd4869aa6c1d16184c63bd7df433f01d91ea3759a4133c2c3f381d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c55d503fc0c0da9cbc957629a5a0e4c336f1f8a97801a37b6d485131e4cc0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0ebaef4f440ae2c2d71ec1355b96c9ba38d3a1e7dffed0506c1555e9f57eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e124a09119f253977c3b3256126032e75f852c065bcc76481e7ad7ab67b2937a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d769b9330da172ede1aaa1d997a678d355b26909a7940efe522de057bc361c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2801aa8f9f402bc533c87d7a34ebf9b7949c2f5ca4092aa3e7e66e913de2c831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9724f254715de4e72fb7f78caf7ffb0dfd0fde104bdc91407ca6ef832cc5d672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2538db68d4cbe754c33f610de946bbb85a5e7f208ce416668d2f457341a7466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8a09526ff58adad789cc130d48575719b703e4ded3d374bac19b16caed0d0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32f4e08da6599e1b99a15029eaa5302db78a2995c66db4daca4153bcf0c5ff55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49eba0ba43edb5776a8b9fa8c50ca3dd64be6762f8fcdb732987ebe3a493cf50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcee4e0e33208b9ecbbe6196290f691224091bc1ef51e68f0d6b563ef88f025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b87dd8847cd39b8a39bf87e5ebf5f7cc333d4f12de3b351422b8f1ebbec7daa`.

Reviewed a9c2e53 against Go 1.27.0's public wrapper and internal/filepathlite.Split. The pinned source scans backward from the end of the original string until reaching the volume or a recognized separator. Taking the greater of the volume length and the last recognized separator's end gives the same boundary. The Windows VolumeName helper normalizes slash bytes in its result, which preserves the volume length. Split uses that length to slice the original path bytes. The result retains the separator, duplicate separators, dot and parent components, NUL and malformed UTF-8.

The independent control checks 15 pinned native calls and 30 explicit Lean profile outputs. Cases cover drive-only and drive-relative paths, a slash byte before a drive colon, mixed-separator UNC, UNC and device volumes with parent components, a case-folded extended UNC prefix, and raw malformed bytes. The volume-blind last-separator alternative fails seven Windows fixtures. Cleaning before splitting changes the preserved bytes in `a//.././b`. Every fixture independently checks that the two expected components reconstruct the original bytes.

The author differential checks 528 boundaries and 60,000 samples across seeds 17, 2718 and 65537, plus 16 explicit Windows model rows. Native Windows is outside the locally verified scope. The claim concerns bytes of the two outputs and excludes backing-storage identity.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/split/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
