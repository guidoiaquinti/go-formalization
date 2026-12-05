# Independent review of `path/filepath.walk`

**Verdict: FAITHFUL**

## Current revalidation

The pinned helper lists a directory before invoking its callback and propagates the callback result. Existing controls distinguish missing child information and the file and directory skip cases. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `b1881df54afb94281e95eb1d24504d1aa02b85aa4188aab786699393ca96c029`

Previous evidence digest `e1c8863f6b2a5026c8287b448d367d0d39c5b5609a411b3b02a5557814018cfe`.

## Independent review, 2026-11-28

Go reads directory names before calling the visitor and when a read fails returns the visitor's response. It observes failed child stats with nil info and distinguishes SkipDir on directory, file and failed-stat visits. Lean tracks that ordering and scope. The differential passed 4,096 exhaustive callback maps, 60,000 samples and eight filesystem-error model fixtures. The control passed six model rows and eight native error scenarios. Omitting the read-error callback fails four model cases and omitting a stat-error callback fails two.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `c11d4868c487fc6c2d1d3129caa5ba073ef93876802d6d9ddd3619611cb54ba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ba7d90d9930bc0c4581eb412c1252492239cefceb6a07df5aea9bd12274d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22e297fb00f6b469a00621578200358a429501a4341727ddf752b1b1c2e3c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ebeb1be8247d830c4d383f17788e32162d9fa417cf52b436985e6a1b1bdf534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cc3f048fdeea972dd67639b5e7d8619e2dbc9f1de060d381e2b22b730b835d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d715c6f6cde736388e4e7009f90ea59d401810730827dff80ea75ba11df1e5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64dd7bcd844be709cb2d338575777907a540b8278c0aa9a2aed251fd30e80c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3de2b39d145025d8636c1508c76f5c4856e6b78780e958f42f9f50e6c9bc940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbfe9eb6608698c64d77bb1d84bd8ad4539afa06059d58e4136eb4c34f6bbe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a81f62695396b81539c5fc953eacc8a841f82ece310f4b68ba350ac31021869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb0bcc15217612fc51a6eebd0734ffa4cf61213af844137ba51bef878531ea51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28421de2de6b82f34334fd3a351e98e4caae53ff1cd5a7a6d07a6f7e78412e37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89a62a727d1d069c0e0c364457281d48e8fbdc5cd231db9c6d8b8da59742215f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d46e83e3681abe189ee42b67dd723b104d350f34a3004574a1b3007f932ae53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90232eac80b88f80e16fc774df3e18d8a109bf58e4fafbabb7e156aeb692233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9403f344aeddd87f474ff47572e366095286209da62dd9625d6f522b56d2b40d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6af4a125dcf578a476f931e7e79ec40bf4695bd3d1fa8a8937afaf5937ebe8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cacfb1d189162dd78b76ce17725e22740285144a1bcf5fa228108dea1c290889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8feed108f027b942bad1fd6595ca30bfbc400300ba5e88f8f087aa2fadb0f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ba6c1d916833062e6f18c19d8e29b8f908c86b4980d49e51d9c7793a64bf78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d5657f64b993a787084c0ce53166b206958ee5b030692230395dd936b83659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ab8280403f9ed2999792fc70f5baa5f4586920c945e01b21eab4c75eb8b414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3da49d2b0ef54134ca7e1ddf6fb7b0cc1d24aa0cc2f17b6b90c82dd70f56119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5da30da54f2ff305eedc1d4999171db04118206857398cdf2e7fc492336829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fbccf043f94577353e4fd536a82e52673eb7b133979446604482eae12fbbdef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbc12de1ab091ede24c9cb8b35e24be29009acc2414a98afcefc8a57cb739f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de2d99e970afa930f347889aaa29f77ac14d0ee7c56f3735ac952a17e436f11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7d189eacae2b8d929e40dc296330795f099160f887fa1b4ba6624067bfd0eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15aa0cf9de43ecef1a1060e03673a8d657ceb00769526ba6303d6e0834b8d2fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d56062a34f78594b0691369de4d8e944238acde8a8c3143f2a3c639a1e6a4a7e`.

Reviewed e0fc147 against Go 1.27.0. The private walker lists directory names before the first directory callback. A listing error is sent to that callback along with the existing directory info. The callback's result controls the return and traversal does not descend into a failed listing. A child Lstat failure is reported with nil info. The parent consumes SkipDir on a failed child lookup or a directory child, while a non-directory child's SkipDir is returned through the surrounding traversal. SkipAll and other errors propagate without top-level normalization in this private helper.

The independent control tests six model observations and eight live native error scenarios. Removing a directory after capturing its FileInfo forces a listing failure in the private walker. Removing a child in the successful parent callback confirms that the child name was collected before the callback but looked up afterward. Nil, SkipDir, SkipAll and a distinct error are tested at each failure point, including exact callback arguments, result identity, and whether the remaining sibling is visited. Reading the listing after the parent callback would miss the removed child entirely.

The complete replay passed all 4,096 callback maps on the fixed tree, 60,000 seeded repeats under 17, 2718 and 65537, and eight supplied filesystem-error rows. The model takes sorted listing and Lstat observations and a sufficient traversal bound. Native Windows and Plan 9 remain outside the local matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/walk-private/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
