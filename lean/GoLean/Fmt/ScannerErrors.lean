namespace GoLean.Fmt

inductive ScanFailure where
  | none
  | local (payload : Nat) (text : List Nat)
  | eof
  | otherError
  | otherValue

/-- Go 1.27.0 fmt/scan.go:239–245. Payload 0 is nil, 1 is the supplied
error identity, and 2 is a newly created error carrying the string bytes. -/
def ssError (payload : Nat) (text : List Nat) : ScanFailure := .local payload text

def ssErrorString (text : List Nat) : ScanFailure := .local 2 text

/-- Go 1.27.0 fmt/scan.go:1057–1067. Returns the error identity, message,
and whether a foreign panic escapes. Payload 3 is the io.EOF singleton. -/
def scanErrorHandler (previous : Nat) (failure : ScanFailure) : Nat × List Nat × Bool :=
  match failure with
  | .none => (previous, [], false)
  | .local payload text => (payload, text, false)
  | .eof => (3, [69,79,70], false)
  | .otherError | .otherValue => (previous, [], true)

theorem ssError_preserves_payload (payload : Nat) (text : List Nat) :
    scanErrorHandler 4 (ssError payload text) = (payload, text, false) := rfl

theorem ssErrorString_preserves_text (text : List Nat) :
    scanErrorHandler 4 (ssErrorString text) = (2, text, false) := rfl

theorem scanErrorHandler_foreign (previous : Nat) :
    scanErrorHandler previous .otherError = (previous, [], true) ∧
    scanErrorHandler previous .otherValue = (previous, [], true) := ⟨rfl, rfl⟩

end GoLean.Fmt
