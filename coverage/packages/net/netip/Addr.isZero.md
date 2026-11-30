# Independent review of `net/netip.Addr.isZero`

**Verdict: FAITHFUL**

Evidence SHA-256: `cc0bac9e6bef1087372779bed6442a7cad43b1b44df40585259cd8344dd6cc36`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4b1ac2b1b513b76779aef50d60f783f630a896eb9c6c151990f40bf0a34117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e24889c7e1629d87297af003261f3d83516f34a86f6835f30f903f21dfb777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8ac501766cb8a5b621e4dd63c838d69fdb71d68ca489a58928ed7617c897189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c2ed70b6fa3318e777c9614a8441ccb13cf4f179dc7fe8e1b53596d3b008ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1e9130a2647b4bdc0e483dae596ab27ad86e565ab6caa09fca91acc9cdc0d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac4fe514fc9a50258294535fb8f7ab2cb148505ffbd4f87b6f92552756852d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db42511197525955ef1bc7b7ce851372dd473e5024c37bdc503504cbefafc4ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ea4fbdf935f2c3d5d59ab8eee1901b31d50a0894e348eec80555310e5b9b0ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc683e63d75e5ee41c36c8bd03d47b031b1c541ac66cd80ac8d26a9678af4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db6ec3edacd8b5b3180ad06b9736af8380352b2809b1bf83077360277b0ccd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d158fcd66ec4e8ab2366aebd770d276dbb7e28244cb0d4dd35743bf0b7096d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `176a3e6d98e1b5eaf8fbcff3198f0d9280294935a191e006b0b642b512b037fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ecfee32f7c2bf14c7fcc1804d6a741c9ba91041a7ba1780389e143a62bc34d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d3c458bc81954a339a1716feb8193ac341bcb18b53f48aaa20e1b1c94ae97f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6867c23d41feef2e339435fd608595f44a10172f79935240a407603b183cffe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9f337684f32388d682eb75418824c1d7dc642141063d517dfaa36fae1156bec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41acba5b5e6077f09a6694dfcda891027016e40dda96112f92daa8d1118707ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e59c9461f166993e0040601c7c7145162590a509b258a1c3e115c652d602204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20bf1bb304863aae398001962b1ddba13536b8c999a6da7f0f4119d4e90df63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85ce15e57cd2ec739d586b9974db3741ff7019afce5262c2ed9db96a89f8136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbecfad42f55ffae5e4b75bb823e161fae4bcc222f91a141986b2deae3d8d809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0449125b8c3e34ae354bad0a6026bacd27d4f57ee894fbdc897f95a60299f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c9d27db834f44b2fb3416da7f536e771b601932b6b0787e9fba12fe7f8744c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91c286cd266536290d3df83ddbcb8d346171f7e48d3336470abcb9c60a1b175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df82a9c748f967fb4d26db12cc92297689efeb92ee5a95ecf6be8c5e2e4d8f59`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. The invalid detail marker determines zero-address status. An initialized IPv6 address with both limbs zero remains valid.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source tests exclusively for the invalid detail handle. Classifying initialized zero-word IPv6 as invalid failed the control. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5ab2fc56663a97babd2b21e792c6ec48e9a97e3e136d3fea3f83f5986f7dc1d5`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
