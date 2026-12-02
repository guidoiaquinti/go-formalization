import GoLean.Crypto.Sha1.DigestReset

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:115–122, with the BoringCrypto backend disabled. A fresh digest starts zeroed
before Reset installs the initial chaining words. -/
def sha1New : DigestResetState :=
  digestReset ⟨List.replicate 5 0, List.replicate 64 0, 0, 0⟩

theorem sha1New_initialState :
    sha1New = ⟨[0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0],
      List.replicate 64 0, 0, 0⟩ := rfl

end GoLean.Crypto.Sha1
