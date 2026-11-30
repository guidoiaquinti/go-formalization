# Independent review of `net/url.UserPassword`

**Verdict: FAITHFUL**

Evidence SHA-256: `951252ab531fd004e67cdc13fae4152b4382cfe621f02230f9b68f2877e27488`

The constructor stores both supplied byte strings and always marks the password set. The model’s empty-password theorem matches the native constructor branch.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. A supplemental Go check rejected dropping password presence for an empty password.

Previous fingerprint `4830a4b439cc134fbf86d4c0debd1136c01b619f28074f1b48df75a6c0d61842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086b141d0ebd936ea3e870a4e07cded127aa9c09dda670c96e4740287e7ec7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c7904d668b894d2ecce23b6b69151b871a9d7f1ae217e989596c568715919f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761574f1830c7ef5b5acb065ebe10c9a9a875374d7e34ceb6c5ede0e3f194623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22bc2c9bf0cc0c894be05c6f87f79ee9344ce7c6311b5ebfd2f4c7045559655c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdfc097b9f7029cf2c33146225346ebd14513e232912d4d7a33df8e9fc03faac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699b76b663c754ba35c7a4d03e4c811cf9eec01fbffc5f96efd538a46a8f369b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469691d99453e3c1de19911ab74e97fea089446d114fa02c9a63bab507a4eb7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077ca39044e5135884272651099a56edfb86da66223effee8048f8be0b37b8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd3d9eb1816d6ff0ee1c909f70dd7af4206e8d1826d9ace8b0c499da748949e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03927c58f1f945095f1c09ebdbdfb7b057d9d19b28a9bf9fa3f86716dc6657e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06709307391f3b7595f199be3e70008b358c4d534d45fe146df2551122c3786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7671a9a939f9e5ce782c71b29f84b4b0a86700cda970d29961f01fdde3b802f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27ae3ffc0735b19b89692f5a0836639cf5cef28ca2871c626da9d8a4d5b7e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02ac3857bcf049f4f6cb543d96e399a4f42ed4d9227957161d1b064b5dd8eca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `259ec3a80c39384a6f9e6b2b3ba2a147058ee9839660060fbbb3a6e1b2a22378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e681dc373e2ed7cb7ad60473beb5c67c8b45bc0f916e874d98485b5c9224e9d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48083be62bebfadb00971b87d775137cc6102bf5b81982c4488158e0e970ef7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c6b7f325638515baf5b6a3f34ea7b1cfa25320735ab897e48a290ddcb5330c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbac2d12164342e69b8e6f10a5262aaeed8894d09725c346ab69fdaa70f288fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a82851dcf925bae2cf461369fbaa8888094c59c6b58368191f1352081fec392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03205f3d0eb0ce4638166ce2e39c9deb7d9838d2b6974b32877fe0733ef2502c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d319f5c3646ee983aba5af94d24fe6778d93da0a2943c4c94d5dea6eae2eb10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61e949218e6586efe5a32487d030ab96e14146e36c4e8f6d8732c3600e669986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54411433b1181c164ddaa0f688ac1de2754032463cec5b670d2fb52061ed00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d35443914ed70238d01c0e45c33f734397e0c25fbf79bddf53a31e6a75de38`.

Constructs nonnil Userinfo with the exact original username and password bytes and sets the flag even for an empty password. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
