import GoLean.Strconv.IntegerFormat

namespace GoLean.Crypto.Aes

private def header := "crypto/aes: invalid key size "

/-- Go 1.27.0 crypto/aes/aes.go:28–30. Formats the receiver as a signed
native-width integer and appends its decimal digits to the error prefix. -/
def keySizeError (width : Nat) (size : Int) : String :=
  header ++ String.ofList (((GoLean.Strconv.publicItoa width size).getD []).map Char.ofNat)

theorem keySizeError_minInt64 :
    keySizeError 64 (-9223372036854775808) =
      "crypto/aes: invalid key size -9223372036854775808" := by decide

theorem keySizeError_negative : keySizeError 32 (-3) = "crypto/aes: invalid key size -3" := by
  decide

end GoLean.Crypto.Aes
