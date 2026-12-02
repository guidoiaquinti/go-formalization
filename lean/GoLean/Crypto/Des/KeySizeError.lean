import GoLean.Strconv.IntegerFormat

namespace GoLean.Crypto.Des

/-- Go 1.27.0 crypto/des/cipher.go:19–23 formats the signed
native-width receiver in decimal and prefixes it with the DES diagnostic. -/
def keySizeError (width : Nat) (size : Int) : String :=
  "crypto/des: invalid key size " ++
    String.ofList (((GoLean.Strconv.publicItoa width size).getD []).map Char.ofNat)

theorem keySizeError_minInt64 :
    keySizeError 64 (-9223372036854775808) =
      "crypto/des: invalid key size -9223372036854775808" := by decide

theorem keySizeError_minInt32 :
    keySizeError 32 (-2147483648) = "crypto/des: invalid key size -2147483648" := by decide

end GoLean.Crypto.Des
