namespace GoLean.Encoding.Json

inductive NextValueError where
  | peek (code : Nat)
  | value (code : Nat)
  | suffix (code : Nat)

structure NextValueResult where
  peekPos : Nat
  peekError : Option Nat
  readOffset : Nat
  error : Option NextValueError

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L780-L798
-- The arguments summarize the outcomes of peeking, consuming and EOF checking.
def checkNextValue (readOffset : Nat) (peekError valueError suffixError : Option Nat)
    (last : Bool) : NextValueResult :=
  let error :=
    match peekError with
    | some e => some (.peek e)
    | none => match valueError with
      | some e => some (.value e)
      | none => if last then suffixError.map NextValueError.suffix else none
  ⟨0, none, readOffset, error⟩

theorem checkNextValue_preservesOffset (offset : Nat) (peek value suffix : Option Nat)
    (last : Bool) :
    let result := checkNextValue offset peek value suffix last
    result.readOffset = offset ∧ result.peekPos = 0 ∧ result.peekError = none :=
  ⟨rfl, rfl, rfl⟩

theorem checkNextValue_peekError (offset code : Nat) (value suffix : Option Nat)
    (last : Bool) :
    (checkNextValue offset (some code) value suffix last).error = some (.peek code) := rfl

end GoLean.Encoding.Json
