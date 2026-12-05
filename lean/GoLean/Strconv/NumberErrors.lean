import GoLean.Strconv.NumErrorUnwrap
import GoLean.Strconv.IntegerFormat
import GoLean.Strconv.QuoteString

namespace GoLean.Strconv.NumberErrors

inductive Cause where
  | syntax
  | range
  | message (text : List UInt8)
  | nilInterface
  | callbackPanic
  deriving DecidableEq

private def ascii (value : String) : List UInt8 := value.toUTF8.data.toList

private def describe : Cause → Option (List UInt8)
  | .syntax => some (ascii "invalid syntax")
  | .range => some (ascii "value out of range")
  | .message text => some text
  | .nilInterface | .callbackPanic => none

/-- Go 1.27.0 strconv/number.go:251–260. None is a panic.
The error callback result is represented as arbitrary bytes. -/
def numErrorError (err : Option (NumError Cause)) : Option (List UInt8) := do
  let value ← err
  let message ← describe value.err
  let quoted := (QuoteString.quote (value.num.map UInt8.toNat)).map UInt8.ofNat
  return ascii "strconv." ++ value.func ++ ascii ": parsing " ++ quoted ++ ascii ": " ++ message

-- Go 1.27.0 strconv/number.go:272–286. String clone storage is projected to bytes.
def syntaxError (fn input : List UInt8) : NumError Cause := ⟨fn, input, .syntax⟩
def rangeError (fn input : List UInt8) : NumError Cause := ⟨fn, input, .range⟩

private def signedMessage (width : Nat) (description : String) (value : Int) : Cause :=
  let digits := (integerItoa width value).getD []
  .message (ascii description ++ digits.map UInt8.ofNat)

def baseError (width : Nat) (fn input : List UInt8) (base : Int) : NumError Cause :=
  ⟨fn, input, signedMessage width "invalid base " base⟩

def bitSizeError (width : Nat) (fn input : List UInt8) (size : Int) : NumError Cause :=
  ⟨fn, input, signedMessage width "invalid bit size " size⟩

inductive Incoming where
  | syntax
  | range
  | base
  | bitSize
  | unchanged (identity : Nat)
  deriving DecidableEq

/-- Go 1.27.0 strconv/number.go:231–243. The identity models untouched interfaces. -/
def toError (width : Nat) (fn input : List UInt8) (base size : Int) :
    Incoming → Sum Nat (NumError Cause)
  | .syntax => .inr (syntaxError fn input)
  | .range => .inr (rangeError fn input)
  | .base => .inr (baseError width fn input base)
  | .bitSize => .inr (bitSizeError width fn input size)
  | .unchanged identity => .inl identity

theorem numErrorError_bytes (fn input text : List UInt8) :
    numErrorError (some ⟨fn, input, .message text⟩) =
      some (ascii "strconv." ++ fn ++ ascii ": parsing " ++
        (QuoteString.quote (input.map UInt8.toNat)).map UInt8.ofNat ++ ascii ": " ++ text) := rfl

theorem syntaxError_fields (fn input : List UInt8) :
    (syntaxError fn input).num = input ∧ (syntaxError fn input).err = .syntax := ⟨rfl, rfl⟩

theorem rangeError_fields (fn input : List UInt8) :
    (rangeError fn input).num = input ∧ (rangeError fn input).err = .range := ⟨rfl, rfl⟩

theorem baseError_fields (fn input : List UInt8) (base : Int) :
    (baseError 64 fn input base).func = fn ∧ (baseError 64 fn input base).num = input := ⟨rfl, rfl⟩

theorem bitSizeError_fields (fn input : List UInt8) (size : Int) :
    (bitSizeError 64 fn input size).func = fn ∧ (bitSizeError 64 fn input size).num = input := ⟨rfl, rfl⟩

theorem toError_otherIdentity (width identity : Nat) (fn input : List UInt8) (base size : Int) :
    toError width fn input base size (.unchanged identity) = .inl identity := rfl

theorem numErrorError_panic (fn input : List UInt8) :
    numErrorError none = none ∧
    numErrorError (some ⟨fn, input, .nilInterface⟩) = none ∧
    numErrorError (some ⟨fn, input, .callbackPanic⟩) = none :=
  ⟨rfl, rfl, rfl⟩

theorem syntaxError_value (fn input : List UInt8) :
    syntaxError fn input = ⟨fn, input, .syntax⟩ := rfl

theorem rangeError_value (fn input : List UInt8) :
    rangeError fn input = ⟨fn, input, .range⟩ := rfl

theorem baseError_message (width : Nat) (fn input : List UInt8) (base : Int) :
    baseError width fn input base =
      ⟨fn, input, .message (ascii "invalid base " ++
        ((integerItoa width base).getD []).map UInt8.ofNat)⟩ := rfl

theorem bitSizeError_message (width : Nat) (fn input : List UInt8) (size : Int) :
    bitSizeError width fn input size =
      ⟨fn, input, .message (ascii "invalid bit size " ++
        ((integerItoa width size).getD []).map UInt8.ofNat)⟩ := rfl

theorem toError_sentinels (width : Nat) (fn input : List UInt8) (base size : Int) :
    toError width fn input base size .syntax = .inr (syntaxError fn input) ∧
    toError width fn input base size .range = .inr (rangeError fn input) ∧
    toError width fn input base size .base = .inr (baseError width fn input base) ∧
    toError width fn input base size .bitSize = .inr (bitSizeError width fn input size) :=
  ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Strconv.NumberErrors
