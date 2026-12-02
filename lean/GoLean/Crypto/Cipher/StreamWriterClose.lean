namespace GoLean.Crypto.Cipher

/-- Observable completion of the underlying Close callback. Payloads
represent identities, including a nonnil error interface with a nil pointer. -/
inductive CloseResult where
  | success
  | error (payload : Nat)
  | panicked (payload : Nat)
  deriving DecidableEq

/-- Go 1.27.0 crypto/cipher/io.go:48–53. The option represents the result
of asserting io.Closer; the count records calls to the underlying Close. -/
def streamWriterClose (closer : Option CloseResult) : CloseResult × Nat :=
  match closer with
  | none => (.success, 0)
  | some result => (result, 1)

theorem streamWriterClose_noCloser : streamWriterClose none = (.success, 0) := rfl

theorem streamWriterClose_forwards (result : CloseResult) :
    streamWriterClose (some result) = (result, 1) := rfl

end GoLean.Crypto.Cipher
