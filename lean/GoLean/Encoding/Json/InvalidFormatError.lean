import GoLean.Strconv.QuoteString

namespace GoLean.Encoding.Json

inductive InvalidFormatCoder where
  | encoder
  | decoder (legacy : Bool) (peekKind : Nat) (skip : Except String Nat)

structure InvalidFormatDiagnostic where
  action : String
  goType : String
  kind : Nat
  offset : Nat
  pointer : String
  cause : List Nat

/-- Go 1.27.0 encoding/json/v2/errors.go:113–160.
Offset, delimiter whitespace, next pointer, and the optional skip result
are supplied by the coder. -/
def newInvalidFormatError (coder : InvalidFormatCoder) (format : List Nat)
    (goType pointer : String) (offset delim : Nat) :
    Except String InvalidFormatDiagnostic × Nat :=
  let cause := "invalid format flag ".toList.map Char.toNat ++
    GoLean.Strconv.QuoteString.quote format
  let wrap (action : String) (kind : Nat) :=
    Except.ok (InvalidFormatDiagnostic.mk action goType kind (offset + delim) pointer cause)
  match coder with
  | .encoder => (wrap "marshal" 0, offset)
  | .decoder false _ _ => (wrap "unmarshal" 0, offset)
  | .decoder true kind (.ok next) => (wrap "unmarshal" kind, next)
  | .decoder true _ (.error err) => (.error err, offset)

theorem newInvalidFormatError_legacySkipFailure (format : List Nat)
    (goType pointer err : String) (offset delim kind : Nat) :
    newInvalidFormatError (.decoder true kind (.error err)) format goType pointer offset delim =
      (.error err, offset) := rfl

theorem newInvalidFormatError_modernDoesNotSkip (format : List Nat)
    (goType pointer : String) (offset delim kind next : Nat) :
    (newInvalidFormatError (.decoder false kind (.ok next)) format goType pointer offset delim).2 =
      offset := rfl

end GoLean.Encoding.Json
