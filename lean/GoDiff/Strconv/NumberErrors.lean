import GoLean.Strconv.NumberErrors
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv (NumError)
open GoLean.Strconv.NumberErrors

private def encode (text : List UInt8) : String :=
  "x" ++ String.ofList (text.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte.toNat).map Char.ofNat)

private def describeError (err : NumError Cause) : String :=
  let reason := match err.err with
    | .syntax => "syntax"
    | .range => "range"
    | .message text => encode text
    | .nilInterface => "nil"
    | .callbackPanic => "callback panic"
  s!"{encode err.func}|{encode err.num}|{reason}"

def main : IO Unit := runTuple fun row => do
  let width :: base :: size :: fnLen :: inputLen :: data := row
    | throw (IO.userError "expected width, numbers, lengths, and byte fields")
  let bytes ← data.mapM fun value => do
    let b ← wordInput 8 value
    pure (UInt8.ofNat b.toNat)
  let fn := bytes.take fnLen.toNat
  let input := (bytes.drop fnLen.toNat).take inputLen.toNat
  let message := bytes.drop (fnLen.toNat + inputLen.toNat)
  let visible := [syntaxError fn input, rangeError fn input,
    baseError width.toNat fn input base, bitSizeError width.toNat fn input size]
  let adapted := [Incoming.syntax, .range, .base, .bitSize, .unchanged 0, .unchanged 1, .unchanged 2].map
    fun origin => match toError width.toNat fn input base size origin with
      | .inl id => s!"id{id}"
      | .inr err => describeError err
  let messages := [none, some ⟨fn, input, Cause.nilInterface⟩,
    some ⟨fn, input, .callbackPanic⟩, some ⟨fn, input, .message message⟩].map fun receiver =>
      ((numErrorError receiver).map encode).getD "panic"
  return String.intercalate " " (visible.map describeError ++ adapted ++ messages)
