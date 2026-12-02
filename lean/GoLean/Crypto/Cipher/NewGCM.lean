namespace GoLean.Crypto.Cipher

inductive GCMRoute where
  | prohibited
  | aes
  | custom
  | fallback
  | invalidBlock
  deriving DecidableEq

/-- Go 1.27.0 crypto/cipher/gcm.go:18–31,60–75,203–217.
NewGCM gates arbitrary IVs before dispatch. The sizes describe the
arguments passed to the selected backend when dispatch is allowed. -/
def newGCM (fips aes custom : Bool) (blockSize : Int) :
    GCMRoute × Option (Nat × Nat) :=
  if fips then (.prohibited, none)
  else
    let route := if aes then GCMRoute.aes else if custom then .custom
      else if blockSize = 16 then .fallback else .invalidBlock
    (route, some (12, 16))

theorem newGCM_fips (aes custom : Bool) (size : Int) :
    newGCM true aes custom size = (.prohibited, none) := rfl

theorem newGCM_custom (size : Int) :
    newGCM false false true size = (.custom, some (12, 16)) := rfl

end GoLean.Crypto.Cipher
