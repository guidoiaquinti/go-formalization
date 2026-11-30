# Independent review of `math/big.Int.Or`

**Verdict: FAITHFUL**

Both-negative Go operands complement the conjunction of magnitudes minus one, and the mixed sign branch complements the appropriate difference mask. The theorem proves idempotence. Fixed controls include negative sign extension and shared inputs.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `c77fa63cdf8e2b28ccbceaf418b62f864d7f6593042392740c16ee2ad8d740f3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f7abad2c553cab0bad732a813eb0a80701ef342705c190ccb580d3aff867385`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `03e43797a9f0214da4c9cc6ea4250c8f892cad7a276cf8023e490e7c07b31bfe`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a38480a0c0a33089502cdc016c0ed87aa7d6bcd3f11ea3fa1ea483097829c332`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a3e00545a70dc8fd56c408e3c06ae45d2db8aabbbd195568ca1bb816b221604d`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `43e2dc9aeca344325f1e8d1e69dd2a20599c8cade79217717291ab4e99312e01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73970697792efd732a0d0842a26a32cee680cbfab178ce7bd741021dd8ddf030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871eb37f06540ada4ac166cebcfc11dab20a389a9fde755c43a0be941019867f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54499dd7e4c753865aa808cb4acf89013815591ecabdc7c85245d79b4fa768cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d6867a1377bbbed3825da5e3e530624b1e1948aff54d078605925d761bc57b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caa050d380911130e24d6c3e75e56ee4e01abd1d9f3b16a8334f7b83bb04b824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1a5dd30e560ef6f7d0ddba8546a24fe9e5931086ba57e778a8078c1bc51143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa7281109bf6d341655084c5dff75a69fe3ae9f909c78c60ec30ccc471a1fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1962eaecc08b93bcb19209e9da6a6dc48c655dc5001b749536aa8987e4cff96e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d5db868ea471487b4d1e00677732193bc5818890e91e43ca08ffd6dc0a8a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4d9094b30b9e0a4668b85f16240d404707b36c4ed3af88bfd6e63589e65a197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbde0203e2b9bd464e64c3f1a8624fec37be29453fc35365e3ea51d49ca83578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dddea9196eba73f019fb922e5c71cac6db9637d40547ccd36e28f3ec4c913e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd455b4f8cb27408050b8f3762d14d93fef9ffb21dd6a9fa951e62fa63da0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31dec7348996864c20e546c9bd9134d5594d50e2ccaf3f35fe708ebc6174318c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3124a9d42592d5bb027052db9e17e28f0c05c21596cf70966854428319fbe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00180b9471faad97e8a9ba14d191d3802b7681fc3cef008089a71b2626d78d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16bc6c0419b00859cd9e88502d56b45a4d8154a6918269d4ff9a86f66e1809e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595152fed5c1dd6074d5ab590dd34859a7952efcf9daf184fe91b8984e485e87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a231b9fe8f05036aa8364e9dd43247278028ffd4097b7a4cfff876b00cd8c636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e584ffc5729aa8c39f5e1251d44ed4df0fb1db2131ca6aba4eabc15b519e6a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc7616323965489f1dbe80855d2ca28c65c8f2304433bffdfe8c0471c0cd820b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94be791af7ceba0c8aafd77d04f8249dba8b9a0417af9a6a27597f076a8f3bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d043e7f5b02d250185478a6bce8d75b0e62a264434f6ba853dd8f13765ba2e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b4929c07369a63f58a500102980fb78e0d38cef81073b905548c76ffb52f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f1f90feccaa6d4e2b2457896a5dab0413c045cab943b138188ecce4d2d6ef1`.
