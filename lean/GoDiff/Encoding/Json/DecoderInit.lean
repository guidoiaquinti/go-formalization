import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderInit

open GoLean.Encoding.Json

private def identity (reader : Int) : Option Nat :=
  if reader == 0 then none else some reader.toNat

private def changes (updates : List Int) : List (Bool × Bool) :=
  updates.map (fun i => (decide (i ≥ 2), i % 2 == 1))

private def report (d : FreshDecoder) : String :=
  s!"{d.reader} {d.unread.length} {d.offset} {d.depth} {d.allowDuplicateNames} {d.allowInvalidUTF8}"

def main (args : List String) : IO Unit := runTuple fun row => do
  if args == ["state-reset"] then
    let reader :: buffered :: updates := row | throw (IO.userError "missing internal reset state")
    let bytes := if buffered == 0 then [] else [116, 114, 117, 101]
    return report (resetDecoderState reader.toNat bytes (changes updates))
  if args == ["reset"] then
    let valid :: alias :: within :: reader :: updates := row
      | throw (IO.userError "missing reset state")
    return match resetTextDecoder (valid != 0) (alias != 0) (within != 0) 32
        (identity reader) (changes updates) with
      | .error msg => msg
      | .ok (state, capacity) => report state ++ s!" {capacity}"
  let reader :: updates := row | throw (IO.userError "missing reader identity")
  return match newTextDecoder (identity reader) (changes updates) with
    | .error msg => msg
    | .ok d => report d
