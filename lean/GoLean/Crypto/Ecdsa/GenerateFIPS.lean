namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:371–380. The reader classification,
generation and conversion are supplied by their respective operations. -/
def generateFIPS (enforced approved : Bool) (generated : Except String α)
    (convert : α → Except String β) : Except String β :=
  if enforced && !approved then
    .error "crypto/ecdsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"
  else generated.bind convert

theorem generateFIPS_readerGuard (generated : Except String α) (convert : α → Except String β) :
    generateFIPS true false generated convert =
      .error "crypto/ecdsa: only crypto/rand.Reader is allowed in FIPS 140-only mode" := rfl

theorem generateFIPS_error (approved : Bool) (err : String) (convert : α → Except String β) :
    generateFIPS false approved (.error err) convert = .error err := rfl

theorem generateFIPS_converts (approved : Bool) (key : α) (convert : α → Except String β) :
    generateFIPS false approved (.ok key) convert = convert key := rfl

end GoLean.Crypto.Ecdsa
