# Independent review of `time.Location.firstZoneUsed`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `1e4d6d7487ff45244992d3373e7b6f98614902f24284cb2774228f81b97bcd3a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae781e9d1bc4b64e573995743852ffe888e653c278c47196f97336c75374de1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e017fea3f9b6e47edc33dd878791e3ed24b1eaf018d1e5f9b78cf368ece28ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb30ee6fdeb785445732f374c78acec691230a49ab0c451fa5fb64ff91e4a3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a3ccbe2c511443713d5e00cbb3c544951072412dd00f4cb270642578e19e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ebfe5ccd2b0bbfc96c44c2ce35c541d8f3b8ba456c7fa48d00e709bf7c07a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e2b01075cc46807a642c00b6c598e087f8d889613b7e994dab35f94437c795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b1dc714e1c94b45113107b4fa05e7821026997940b112efced46924fc40c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f06918feace862f4c387e2b319c6998e06b7c26e9755e090462b3308f1b9a921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd07156ba410165e9fe765a74ca7fb9b74fbb268966d6e6c0bed16ffe93ccf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9138a90282fd705b113f7b70290dbacecdc9405ecf4358140dc98728f8963fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0f99f6d424e2c14b746d5caa4d4e879353896148e599a920dc650af921bfb16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9f035680a36364ad4a53c93d92ee706aac879345c16c0222b438110d0a6274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdded46f364a77ebc81e5f9281d67b7699ea0a6a352d74b44e280132aa00b521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de351e256c5f83a9c893cf1f5f4db5dae4a6981f1e141428532abc70ffaf788a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3432b14a3988c48fd1fbca526aa0454e18f88a6fc95fbb710234d5342bbe4159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b866fbb173384f6de4bb83173b069c7f5c807f5ebb96d56dbec901af4ff313a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4790372fe6228a98ccd3b9199379693635588829f356ebe37cc11ecf428da045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bb0499675dd916b124ca1cad103aa34a23099ea14f2b7abf506420fdc13e8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ebdb83bb7a249efd07bf8fd29b0f758dd386ab8a14b157fb22a93195ee18503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a23760a6686bce13a20a44d0e30404ae3fee338a404082f423c1c9549dac2ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `920f2a2cec91cc5946800b7fbd6a9d6b7bce08a2674a79ef4ea66efb4dd037f4`.

Reports whether any transition selects zone zero. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `6985a1a435c27703f3ab5ef0b4e344c392dac423a46094f4e8c0cfeda06c1b82`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The predicate scans all transitions for zone index zero. Always reporting false disagreed with four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `deabdaff509ccbd1088bc0dd793f117a60049ac9b132eff6ccf8b7971543d521`.
