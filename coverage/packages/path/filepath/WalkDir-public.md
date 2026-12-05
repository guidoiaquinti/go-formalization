# Independent review of `path/filepath.WalkDir`

**Verdict: FAITHFUL**

## Current revalidation

The wrapper reports a failed root lookup with a nil entry and normalizes only the two skip sentinels. The callback-table replay checks ordered traversal on the fixed native tree. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `5cbf1b4db657ba9e1e4b9f8ba5af0457d02f00882493798c1e601d91e8038fd0`

Previous evidence digest `21c4ce4698151ce4b8c98c8dd6820c487f0479249a36b8ace6a21b5a8951d376`.

## Independent review, 2026-11-28

Go calls Lstat, invokes the root-error callback with nil entry if needed, otherwise converts the file info to a directory entry and delegates. Lean follows that selection and the exact sentinels. The differential passed 4,096 exhaustive callback maps, 60,000 samples, four native missing-root cases and eight model rows. The control passed six model outcomes and six native sequences, and distinguished both treating SkipDir as SkipAll and suppressing a wrapped SkipAll on one native case each.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `cc43973cee3d7aa4f2314da096749881bc2352484bfcc46c58707ac68213313c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5190349025e51a5c79640b13253711ee597f994424c12ae89b7ae5843471d93f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89bcbbf3c611d9706de8113477d09e412c602e4b8d8846a2928bd034b46cc4ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73d6256678e5b30ea11a5e9af3172450045e488a1cc0c103a4e5c09e75edd25c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af8345e53363d2df7b8419f692a9b6d547f193f1c1ff550803c248216767d448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca34b1fde269c4d0f5a53baabf5377c3e215d5de0ca4f61a69c37babc7224faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3014fafe8b7be8def29e6cbba3843c85838008d6543e78edc1dfaeeb830163b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7b00da98784ef7df0574c69ffba5e415eba7a39121a66d5b9786231c2eb42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ba03a7a041f6c5016fe669c5ed041c31912f48849d7fe5e2b50a240c252320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a17951b72c3323faa64401cc52a9375cbd5556ad146527da2b8b95ffb8bef83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f555166ff7042245a6051c9ee391533990d44668c4673ddcbd47bd8658eceeb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e6d5d63176e085d09f85a5d57ac679ebadbc02ceeba0fdedf114089330d1d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f799b23665fead5b68667071b6a28430360a4184de334361aa3f786b82a037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccb81639c5fc00dee134b26e2f919a1fd8cfe6cb6fcaf408cbcefe70bd7b4fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ea39596973d50663b2b9e13416bdb0c4ebda1f2e4b9c4c2e3ade4289f682f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c703dd17440a541b4d6acc1588da70fe2c642996a9bcfa7c090285ba553993cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e87d578e287707f937ff86119e96d2b2e942c0d9bd5ba20781afae16c172ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b00d426a209aa3feebf00cd11d1e3fbbe6eabc1caf9804439389b305e92d52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `123a925d5b0cc6f30aa24ffb00d63482f775027299d3de3d9bcb52a7f2f64c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7109cdbebcababc7a35a56a3088c122d0e8eaa6b2872f1ca936bf567b009d6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de16883c0cb6bddcb57e0f4b5d823119ac9f050117a376ce3f5904f252cfd0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8198e36d488848263a47ba858f485878aebc9133adbdadb7d2db75b9bc58359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef13170010a697917b9838645b9afe7376aad7dca38713dbb6189a2e35697bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291539fa1094f783b0e38fe209f66ecc7d7178e7670a1166af9a429b44f03f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac5b7964e22c0f3abdd8266c07a156f057d9f6623229de05a906c5d1d110af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a73c12fd764f26cca8d1e665c40bf05590d19d37525036371e3232d23abe38f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `071d886551ced29b97d84c43c42b14ea5b61a5a1849eb9837074207767cd8d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527675fe2649a8bc86ca5a1dd694013d6005f523423fb7f80454abbad9d8faa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1228aad763dfcf1cab1f8dff1145a2b5654c70e12de08ebbc0affbb04b86200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3add418795a302842a63832a96553b1f94aef9f661861460aac564658745a940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3241ffc3da3e150326dc7908e12fda2be314ae5208c72aa55a2e61280d6b7df`.

Reviewed c6756b3 against Go 1.27.0. The public wrapper uses Lstat and reports an initial lookup error through a single callback with a nil entry and the original path. Successful lookup delegates ordered traversal to the private walker. The wrapper normalizes exact SkipDir or SkipAll sentinels and returns other errors unchanged, including an error that wraps a sentinel.

Six fixed model rows and six native sequences passed independently. They distinguish SkipDir at a file from SkipAll through the remainder of a nested walk, preserve partial-directory read error and continuation as separate callback outcomes, and check a missing root's nil entry. Treating wrapped SkipAll as the sentinel would suppress the independent control's error. Treating SkipDir as a global stop would omit the later root-level sibling.

The complete replay passed all 4,096 callback maps on the fixed tree and 60,000 seeded repeats under 17, 2718 and 65537, plus four native missing-root observations and eight fixed model rows. Filesystem outcomes and a valid depth bound are model inputs. Partial-directory read errors were supplied to the model. Native Windows and Plan 9 remain outside the local test matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/walk-dir/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
