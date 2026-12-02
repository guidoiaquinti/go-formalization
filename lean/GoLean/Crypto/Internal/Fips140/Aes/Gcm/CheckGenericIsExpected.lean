namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_asm.go:49–53.
The input represents whether an accelerated GCM implementation is enabled.
On builds with the no-op guard this input is always false. -/
def checkGenericIsExpected (accelerated : Bool) : Except String Unit :=
  if accelerated then .error "gcm: internal error: using generic implementation despite hardware support"
  else .ok ()

theorem checkGenericIsExpected_generic : checkGenericIsExpected false = .ok () := rfl

theorem checkGenericIsExpected_accelerated :
    checkGenericIsExpected true =
      .error "gcm: internal error: using generic implementation despite hardware support" := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
