# Independent review of `archive/zip.dirReader.Close`

**Verdict: FAITHFUL**

Evidence SHA-256: `79040379ad2d60bea084b97a62bab45edaa8a41cfef21b0cdd6b7a58b20ce09e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a2ee86973581872ac441cae7171937f2e878e632e53a645785b67f0fd1afd167`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ab2b54ae4489ab5232727bf646490292a6e67ff76e0b49be35a4212f88d28bc1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `070167690561871169dff1085fc5a61f8ae0909295ff8be099d0d036c8a15c5d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd198d8463ca102a85de262ac974e035b9e34b5dcbaf15bc1c27b06ae231b039`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `505e27ceee415e633da6589d79cfc4093de8f4257b7ea372b2277af7e35bc8e5`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f7a1e89c14aef2684946764cdd579008d3515a0acaaf610f5dc0ac410460565`.

The pinned body returns nil without reading the receiver. The nil-receiver fixture rejects an unnecessary receiver access.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
