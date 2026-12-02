import GoLean.Crypto.Md5.DigestReset

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:116–120. A fresh digest starts zeroed
before Reset installs the initial chaining words. -/
def md5New : DigestResetState :=
  digestReset ⟨List.replicate 4 0, List.replicate 64 0, 0, 0⟩

theorem md5New_initialState :
    md5New = ⟨[0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476],
      List.replicate 64 0, 0, 0⟩ := rfl

end GoLean.Crypto.Md5
