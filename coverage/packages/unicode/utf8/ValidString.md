# Independent review of `unicode/utf8.ValidString`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `2fda05f5328c49859142725591a973e2a8f789965ff494118c1b414953baa9f0`


## Current independent replay

Go 1.27.0 on darwin/arm64 agreed on 66,603 boundary inputs and 60,000 samples, using 20,000 samples each from seeds 17, 2718, and 65537. The raw string implementation has the same block length guards and classifier decisions as the byte slice version. The registered theorems establish ASCII acceptance and conditional malformed-head rejection. The whole-string comparison uses an independent scalar oracle. All nine controls passed. The two altered implementations failed two and three fixtures.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/valid-string
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/unicode/utf8/controls/ValidString
```

[Comparison](../../../../difftest/unicode/utf8/valid-string/check.go) · [Reviewer control](controls/ValidString/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/ValidString.lean) · [Comparison](../../../../difftest/unicode/utf8/valid-string/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8cd3727489503f789d98bdcc03972bf29d250ff3d781220781614bb56d189bbb`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4920b057aea927d2c454d79580c382c42b81ce5b6009abd4f27bcfffc34b2adb`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0bceddb2a9c0c2e08ee45c7ad05d890d6a05502064930ec6272b44070429d50c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f28b13ff282249828315e5b1d7f80e15c5129475433ee3579a6ed92c220e290d`.

## Independent review, 2026-11-28

Go uses the same nested native-word ASCII guards and multibyte acceptance as the slice implementation. Lean reuses that scan and proves ASCII-only acceptance and rejection on the conditional malformed lead. The independent scalar oracle validates all bytes. Accepting overlong encodings failed two of nine controls and validating only the first rune failed three.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 66,603 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `c82f670db61ba82ea2a8ab2310380099c5007ac89b3e422dbfbb1c910d1c54f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d642038c08c0604688e41c061f3360723e445c418d064fdf80760d6d8d4e96ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299acfb96c510a8fa1aed9bb46023446807aa6e1c1c42b9ebc7e1273b6f82ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9e88e217141a7318e809f2b452802c48449d4bf09ba2a5ae62a8ce84bc49ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c61b4f76c6dd27f98800ce9254b1dd70dc0d51779ad323dd3e7ce37dd1ad4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa9b01ab969fee3e040ffaf62d380b018520fd90179f24c722ab105f4224f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cd4340bf741b2085aee23c4cfe3585a9f5449162b17bfe29cf6182ab3230010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c5e88272317491401fe02cab8cc4465adec19b8e2fea06ddec2bd365aa9e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115e883b7289801f6ec0a8d72ba1f24414f922732aca085c79173f67d014c93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de25b6a59e46b75d1925c54fc4dee42d99f07f136d2711d25b68a683d66e38f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3145118329684d07202e73c47ec806c2f643476f91697f11193f61ab8ff2a3a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7844bd259476ba2c575e38e1b5028794214c3582fbf018e9fe5637816951e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb7b93d50f9620a5fe8f815435d899b0eebb7f53ed7fca665d465e1e6b7e0a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3533a93b49d269a059e555a7895e3ba962ed426d265c0b3e3f15fe3fbaf0d486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e165e41501b5dff8240c762ccc9384384364f23cd3dc28889eb256e0dea6ce9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb9f3c14164af1c3c0583fb01076446c8fd01839389fde721b8c9300479a5c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a39cce4545035307b846509d79861675142eb6fd150eabdf19bf358c77d72d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26fea95d84d700e700f8b8e9a345e4a343fc8777052f4bdd47bf4e647656d2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c8ffc3ecf87a07574b8962e769594fde9f017f97d46fa4849edbfc58d24e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caa81826b3a9be55c4b1bc47877e59b9e3dfe432dfd17ef7321ce130c01c84b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9811a77672ffbcf4504db425a85ce3dc17565e863b77a2fb212d6f65c6fde78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da2340e11853ad70ec9d28552ab06f169c1434a6694f089cf40bce64089f3c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40ee39c6a053d04a4abbd09216a613aa52903792897c3cb2c705e897b7f9b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6145693c2cc6f6777504da71ca1e10adac3fb50a6e7cd73418120a2bc36198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df1c5d6cecd6eb6bf14b7346271fb87c646681a6a8c8629bdf8c88e55f36dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa681779813d7a5610df4f698027e1eb0904477c9c4fc3e39e9f3f2214279918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed0532725555e9de6695f2c38e73807fa08f662b46c369fdb2654af7239c9879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a4c26be49776a2af7c17eb5297867db404ac671a1d3db2ae0fd34f630e0346f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff606a83fe51d3263280c7af9a9820966d73dc04b49b0dfc3d4d39d206928af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae61e9b7abd8365700554bb5cf5060f73a22cb4f6a11ae66a360111f77cd6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf129e02bbcdd7f0339ca9cfefafe4d0092a713d82274cdfcd35dc056a21abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a64b66661fc8ac8b342ea0631a9843793ae5a38749b29927d8cbe74fa5ad5cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52358b1f6ab56adcf37f46a1d4c82d180358ea8dc53053e397f9038731caa1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3334d5390fd8399b34884503cdb25d145e58fecd88cdc4c57e8b26ab3bc9d7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0e379046b21f8cea56023479fffcf4b5a1d916a4eda4772039f9513f0d5ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbb6fdca51ec147a0c47b0475346cc06671fd4d0b25f1a1be6ae266fabd003c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eec59dad903e8af491572adc3f6ccaed4b932a8dc71806842e7ca83c33e4eff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9748a0003d85776603c48bd04bdc4ad28b9c6369edb83e59e662a25fde4a1620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a389c526b9dfcde817e99b3aedc96a81ee53db183442dd70cc15222063847cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41933c5ef4877e4f329f8120a0a023616088e59fc5cda23d869de4a3491322bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26df33d0d799caaf81060c6d7fed747e3db392b2a15bbf84b4975723808b1546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8efcf0316e958fbd4bdedd6aba58b0803091bc7dbe418a39f13748a4ae7ced9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88fe9f62f75f9eae1fbc0ade374b2971980ba7dc01ece50a71c2526c5ff0aa29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8abe7b11afb267bcf4d6214d78cb7e9fec65184385e3f359ba0a7d8cd75c8d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a878801cce47828892896b5bec42f97488894d00f8bb1fd55c0c19bfa875334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684600fd84261995a18cf3727c517e4019d3a71ce5b96741668abc3c06235163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f587616b98fe8e0d220dfd01bad2dddaca759c8213810a53452677f48cf399c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4fc1c6016083f433316041833ab16c6b9c1503a67aea33e49d305adabe8bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4420a5a3c5cc1dfad2511aa0137a7f15d206a28aaf52d7ead3280e63b2017ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907986d6f948b248e9c540f890a29eec650ca821808505d7053cde90e1255483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f664a59da709b0b7e31c0586b47cf1757e0580cbb9437741ba43ffcf7c2750c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f4def964828277e32365f7b87841f29004bb0951742e03b933ae109add72489`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60ca6acf8be6949f41cb6d0ca5664cbbd4e5e681a617d94d6ebc0fb82d6994e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b19f077752f69b8a5ea0c6a94c2540ce7f2597833e97e33db3e64ff99fbc8ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68100f36d264b490ced1f406f9711fc62d45f3a98b8a721b03a346f2207014de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3e424927f87a630398a8a46dd620013bf24f3e45334427409b7cfefb322fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b200e9099e2168325dfd8b6b3b52b11646d0c67c11e90dfba1f3c2deb80012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496d12457cdb489271e99fd6382b596060c1fdb8fd98ba3364903862febbc934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63497e086b7cb7dcc4bcc096866035f91332eb4cd2a4e1ba7c369c2cb5adaa72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03139cff007453b5b0cfe17bae6b279c5c031840286edcb3748a3d9c1513f130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `050f8e7e52122448144a3e77ffb4f0417dcd081e2baa42c3162c30b0a112a4d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `268ceb4e54952e5e4fcaf95dd9b22f88b8236bc11528595754c5485736edf57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca39cddfc0ac096de4e5f3f69fa0abcebe6a9f6fe403da6ad9a889f8c63498c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba017de77fbd69b932300d253a4d72d94b3ca10dea911e67b949a15236c7270b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68c525b71a8e1415cebfefb9041b9316dbe4726740e3d0775de938a869995ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3dd59594a67ab3fabff91cbbc6944ba51e1e8670e08bbd713fa7bf18cf82d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c371da4426a5020a00d4b30508e11d3e4c8bb366a56005c186f24c63549a685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5519da62c60309e258efdb41ce5adf735e2eee5d6a95bb64b016a573478ae43d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a23412fcae2a27aecd7e5b17a9dc8a9ae2b98f95538c6c4202eefea2962569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a8524073b799d36967c78e022aa1d2a7e7f7c5aa0e4095e23c3690639ff41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49017c099afeba363baafdfb108f7c35600c6e51f24722b4549137861ea5bcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ec04701bf757143010eecc82eec12687fc9ceee6cd4afa56c36fb2e3075611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cabe805237a17bb72f63e0d9f6d30794b51db8e91cde437ba443536818d401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f107c49cd0c43af6d05feb3594e05af9edf77edd71ce05415169122a835df78c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0dffec957dc03d49c18538045d2473608ff64c20daa209dd9dd3ac8ee35ac07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b656d32ff54b7c77846172d35ed2203ae86d7e79a3d559c0467cd2ecf765096`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6606f60f0626f8a4da0cff712c4fa7cde645546a05927f46df374e063fbde0b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c091bc9ad80538af098e25af098a35c495e325390f6a8497d73f427a8469769b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7018c3d456362a1908ca190af577448779db8c846c7616e13ab982b2e681dfc1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8b28234b3605e74ccdab5224c9d801d2ee5cba75fc630396cee276d5efc3fa8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fcce9890645e8071141e3f4c3218f146cb6eaef6c5e875ff231911017d9c48d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3053a00bc7c4dcee540f3f0ef25f84d6aae818448b9977c9f15341e200dd7ce2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dc538a34760b2f3ea7e0207188b3cff44ee4076cba53b122edc0b4202a80e7a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7db988b66906ab1448a2fdc1681f5825066fa99953ba8b0c40baa69b7cfa908`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4369fe4122272980756c612c34a966d977f884636510c3ade9ba107b343b3e9a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d2262f7ecefc7812b152be5407e1d1d5bfe62bbda2c428c82054180e95c678e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `789f9c39ad88ed93c116e928c99a0ba18e15b02389380bb0544dde2e3174c92f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23b74cbaf5faf5b88a55eeeed38e1ba2ae468b97b253702ff99868f4c59d036d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08796074854c21cb9f3dc0b5895da0998e1ead0e006af57d265c66f63e25f43c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94f79bf2d7e0044e034f4f6584d5a1a2e1e4f10878e5fb7a13d9a71a464f1015`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b62d07a04f63c42e5f41ea71be95ca968e5fb854064a9699afe40f134e5884d0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e7f4dbb954a5cf67796735aeff1ec017127ee1ca3455c83baf882c0103b02ff`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `188e34d035b7b0a32aaecf7e8730af876e9a527edc7deec82d029bf4fbc2cc40`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89a6abe0e667ce42e406fc2471f1bf5258aabbd2ad3c4e1fe511cf31fb0abd9e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85d23ac1a354fe75659765a65e17251cc524f6bfcaec82af037292c64baa017a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7eb9300d6a3ce659ef5ab4dfdb29e3bc44aec871d48cc70ac7f69e5bc7c99c6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aba84fe6bf2a0da90af240014c606f5834cae6824181ebb98abc9a99a926076d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9b7f141b43972eaf4e0ec4d97a8ce22cd52d21a0344b2b9553be9ef416be93d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbaed02bf74728026b251a07f0d19c842f4a53fa2738957cb9c92530a0579325`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bc73bfdb45b038394315ab0cf4e39e97096b741da3e418eeca6e29960096c8f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51011a4d870b3d1f778f1e6716367791b7d18c5c1f0d7d4ac357398adc7dead2`.

The pinned string validator uses the one-, two-, and four-word ASCII checks and the same non-ASCII width and continuation conditions as the byte-slice validator. The Lean model shares those branches and proves ASCII acceptance and malformed-leading-byte rejection. The full string result is checked with a scalar oracle on the comparison domain. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L521-L567)

The direct darwin/arm64 comparison passed 66,603 boundary cases and 60,000 samples with seeds 17, 2718, and 65537. Boundary inputs include all one- and two-byte strings and a range of ASCII prefix lengths followed by valid and malformed sequences. The main comparison uses the native eight-byte word width. Run `go run difftest/unicode/utf8/valid-string/check.go` after building the registered Lean executable.

The independent control passed nine fixtures, including UTF-8 after long ASCII prefixes. Accepting an overlong NUL failed two fixtures, and validating only the first rune failed three. Run `go run coverage/packages/unicode/utf8/controls/ValidString/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `a77b2ed218ad263e9894846dd79c019efcc34c0252bf8d80fe2e4622de84fe3d`.
