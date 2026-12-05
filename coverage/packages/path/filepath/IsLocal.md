# Independent review of `path/filepath.IsLocal`

**Verdict: FAITHFUL**

## Current revalidation

The pinned lexical rules are separated by platform, with the Windows device query supplied as an input. Native and alternate-profile observations retain their recorded scope. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `903b5239733aa64ea2cca0acfd3bedd216dd50321ec50836b2cbb260495186a8`

Previous evidence digest `3c3fa993be783042e0e87b89eea02b6c7f15cb8be74c1d5ef8a95fa14a03f78e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `16464e4c7ef3edb908cadacff24f845743ff906d099ce8693d6e342cd9f9abf6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f6fcf969cecf823ef247c9ae610982cadb8da55e1abca49713b6ed841adbd291`.

## Independent review, 2026-11-28

Go checks emptiness, profile-specific absoluteness, local lexical parents and Windows reserved device components. Lean preserves the base-name test and supplies the outcome of OS device classification for extended names. The comparison includes 533 native boundaries and 60,000 samples plus 63 alternate-profile observations. Controls distinguish skipping the callback, changing its argument, calling it after a NUL and mismodeling the relevant superscript and Plan 9 cases.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `785a2243c3285bf68ba65fc7a3948ae8b95f57d035cf4f62f1d487c3086ab7d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f418165b7244d8ad19a23f64cb66207411066bba266d0e42d9ed56631c564e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9863ca670c0880feccaaeae74de385d668f0241062da56b62a2577b8421172bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aafd4f95169a4e048b018e8b08a7e208312774f21bf3fa16a8eaa106d336ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8141132b2afedb609ca2222aa08bbce68fdddb7ce5f7e7cae5ab19a4df1902ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e483c9ad9017cb3f31c9c8901ab066cd23ac6c08bae67f2f0d62d581232a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86230681c2da7e099479da7cf785b03834b6573925357ac6341eaf7e9245a680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf9d54af59d3ab2c1c82e00c85ced2850682a50397bbfa738617695a04a5520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd944b4e04ad3538206fde536da067c5905316dba041620f5faeaad699d80370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `903a7d388902069f5833afe8bbb99c8ed38fc04e421bdea7b7d93e476b461755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb53b7e7a121de56ed79b3dcdabd7df19b70f2dda8049adee333a219cb01cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c97bc6737f7da90bb173787e6f61c1f957364dc9269c226a9a4bb8a513ffcc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04277e55c396dd6f83e3f0654aa36e26e2719f0a8b03684ee81526a3c297f554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90da2c0771f4a663c97a0e6304d523b8854c55baf4315cc1f521146ef49bec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c81a877d1a1f79737ef0379e6683385d10737ef36e6c6c47f7d925470a12907b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e751648d16d49548361812eb69378554d829a2d0bab748d558fdd0fcb3b2ec5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942a51fd4cff0dce8a87e1b93381fd10a77af56f587baeda88fd08404330df5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0731cbe75c2ac087b1e78f191e05d0210831e3a71767391e451379b7e9dcc93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ac5ceed6bc5ce9d64eb5ff9ae196316d9080f1c52315b5c2a2536ea5110b51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8a361ca9c1f815fc1206040d1f3ae4bf774696381fbc0cfedc4e2a1ba110bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af11d30f3f851139abdc03acdb4c966ba3050ca635e565cc5c1ede9e320839b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `895eda04e4e40ce19cb0402c7250e25e266b941098be367fed00b02ad8bfd34b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8af8c0d0b4388d5f2c19548598dea551d740e175d80f22edefb17211cdd5d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cca37b3a258efa824f00bf2e269076f7e4b5255b4000aa6952e5e270b56081b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890c8d94805447c7f5aface577aa90cf625902901a85a902abbfe3d240020c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b203d964dafcb4fba907824a671dc57c22d2e28b891aaebbc953fc4434f8bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a993a7c7855df108ac41965883d8b8a85a0fd946b2b4d4e1c48541dfc3bee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be6b086a6d3644929505b451a41ae7c93054f75497d93f7682c2e0b041d0f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c008c7db1b030d8c4d75002ffc9ef5ad5e62c4c9b2d278444db97fcbb606e112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30661142bdcb5df8f990a0f3a0668ee00cf84f6552584d6fece5818e54014daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc2a5d158dc794223f43ad53d66d992c12464118c58d97c4644abb5ce5b8ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758e62e534c680d9d68972989e774468837cbdea1e0aacc5e7d76e1e4d3bcfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9404dfe8812ef849147c33c6966de6b537fd8131c11ba0afacd25410de1163ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff1d906f2f50c6c0b53f793c014de121fcfdfceedacab64f50fb4037a147d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9200296e67175bef53fe674e156d0a4f84a64e3a5510d7809d0d0cb0e510a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a396335adc989597abf3cd22076f69bc2b6e9433793a22235409a628f5580b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46b709dc1c940eb0fe289c82273b5ef83147cf547e31bf9172bffbb8eb5e2a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598a73a03323d1e65f01640457cabf44d573a890537fb8ed7f8f8483025bf17f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726d8e38406ba5f021359638dd808f9d5200767f617781c6c01e8d2ba9db9667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e672f063a15a3f620587c596b800cd2e924ac2ae9956944be218f0c291e56c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `787a92ca0e4046ce513d56b7d45ae92c0c53bf796b6569b0a0520a270e937e8a`.

The pinned Unix and Plan 9 paths reject empty or absolute input, clean paths only when they contain a dot component, and reject leading parent traversal after cleanup. The Plan 9 absolute check includes a leading number sign, and the Unix check uses a leading slash. The Windows branch rejects a leading separator or any colon, checks lexical device names before cleanup, and applies the Windows separator and parent rules. The model distinguishes literal reserved bases from names that require an OS decision, using the original raw component as the callback argument and excluding embedded NUL before that call. [Model](../../../../lean/GoLean/Path/Filepath/IsLocal.lean)

Pinned darwin/arm64 matched 533 boundaries and 60,000 sampled paths using seeds 17, 2718 and 65537. The author also verified 63 fixed Windows and Plan 9 observations and cross-built the Windows checker. The independent control matched 8 native cases and 29 Lean observations across the three profiles. It distinguished ignoring the device predicate, altering its raw argument, invoking it on NUL-bearing input, treating all superscript digits alike and using the same absolute-path rule for Plan 9 and Unix. Native Windows and Plan 9 execution and the OS device-name predicate itself remain outside the local evidence. [Comparison](../../../../difftest/path/filepath/is-local/check.go) · [Reviewer control](../../../../difftest/path/filepath/is-local/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
