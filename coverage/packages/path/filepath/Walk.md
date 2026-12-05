# Independent review of `path/filepath.Walk`

**Verdict: FAITHFUL**

## Current revalidation

The wrapper reports a failed root lookup with nil info and normalizes only the two skip sentinels. Ordered recursion is exercised by existing callback-table fixtures. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `3b41340b789c6d1eebd20f7a1c8e6fb2128dc17c855f4d26146bbdd97b1a47cb`

Previous evidence digest `f1f21d0ae1c187280fbb09c3cf0d51715e97c51bdea0481ef1f16e65784da306`.

## Independent review, 2026-11-28

Go calls Lstat before the wrapper chooses the root-error callback or private walker. It suppresses only the exact SkipDir and SkipAll sentinel values. Lean preserves those choices and carries distinct tokenized errors. The differential passed 4,096 exhaustive callback maps, 60,000 sampled maps, four native missing-root cases and twelve fixed model rows. The control passed six modeled outcomes and seven native sequences. Treating file SkipDir as SkipAll or suppressing a wrapped sentinel each fails one native case.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `bded57b0b8714c9e7560032576105080ec5c0ac60cc503e40427b010b9478a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d4b928418852b95bc7e427bb7cbdb74f5d2d13c571f045c582ef3fcfaf381a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61b44b25380bc72154948e718999210ab924e1056ed42a0331f506acae624cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9d5c94cdeb7e1e2e782891dc5afbc5ad3801d6854fbcfdfa1e4da9ad4f3b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80772d9b18fc89ce67775d43eadd3f57b5dae012a3707861c2ba72edfbf69ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1632a925a0c5264f6f9d360a90ca598c3116b017e4d74a17463a1f61679debd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4a0904ecf55e11552c08a39283c15970d065cf1e1d44f80ee5b53ce7cfac4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b3368c39890f3d6866b15ffe37c0506fdce4a9de4f860cf92ed098cbe3ced3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68fc3975043d8bfcd3a923d7c2b1ce22395095deb45a74eb4e1bbf8d6cedf07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9979ea42c8c0348e5c6c4a12c5aff6e12ac49889533a9ad77d504d335fb49e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b95c2cc5e9105dcb4145892158b1728f096163149587dd13fe145d887b72395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76aadc5c21d08a49729acfbfd23138bfa38d74e912120989c8d12eef264b8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f05a7bc0ff0309275b7e960874d484a55e38b29867f832fc4bfb45b2902f19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4d49906f952aa443d76d82b69bdec44b96657dbedcb54b1f1516c79dd921fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846af95a8fe43e33a457006f76bd1daa888ae49d8df1befec097992b6aa86bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47847d94fa68c5cc45c46001aa713ba5d95b8da7a34dc8994dc2b1a38c1098a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4940871a432c0e8d61a42e67527a6a6c3a070036d8d2ab59f33d1ec450750645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05b7b6042f304f20665c46a6055fd4bcff4b819d687c943bc37d299e64758e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b5d28b678e7938cd459184c08375b70ecaac61b2dab6827fbdf9517a91000c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8687bedbb25c4ec6c38457f441d5046cf26ff7d914ded508a792f47088ec44c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a74366675e9fa732a001b40eba539267d178d16b6dc91d822a65b077908ed6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c82e531e443fd90cb31caf3c623f87f4cc540e5ad7ed0889b835a0bc9d2d35b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf507a83a0fe1ef0944cc008460c86fee941065799f5a4b68bb4a0a81043c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7b500b1e2d134a3f7171e4121d0dcb6d495b425ecbdc3d3cad4d411273f332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74462ed10b83159094d48d01ca4b41a9b7e0e476bd242f2f3ad64ecc5bce9c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6375b52e793bb67f4b3a528ccfdf2108e6eeb282a4ad32ef1433bb5ecf859ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4dde631027dd96e142fe949cf59af98cd0008dc35cbd09d17ee81cc16e4d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58495f7063399213f04efe924afd0f566122c66db118ef2cbc81b14cca893972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a61ec07c12b9e054f5edc84fb6def6bae6d8e1e851d05314bd599ff8fff02d7e`.

Reviewed b6a0ffb against Go 1.27.0. The wrapper calls Lstat on the root, passes lookup failure and nil FileInfo to the callback, and delegates a successful lookup to the private walker. The public result normalizes exact SkipDir and SkipAll sentinels. A wrapped sentinel or another callback error is returned unchanged.

The independent control passed six fixed model results and seven native sequences. It distinguishes SkipDir from SkipAll in a nested walk, checks missing-root callback data and exact returned error identity, and removes a child during the parent callback to exercise the live Lstat failure branch. The child was already listed and reported with nil FileInfo, and SkipDir allowed the final root-level sibling. Listing after the parent callback would omit the removed child. Treating a wrapped sentinel as the exact sentinel would suppress an expected error.

The full replay passed 4,096 exhaustive callback maps on the fixed tree, 60,000 seeded repeats under 17, 2718 and 65537, four native missing-root outcomes and twelve fixed model rows. The model takes supplied filesystem observations and a sufficient traversal depth. Native Windows and Plan 9 remain outside the local test matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/walk/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
