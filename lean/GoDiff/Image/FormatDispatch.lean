import GoDiff.Math.Bits.Tuple
import GoLean.Image.FormatDispatch

open GoLean.Image

private def codecInput (tokens : List Int) : IO (List Codec × List Int) := do
  let name :: dec :: cfg :: fails :: n :: rest := tokens
    | throw (IO.userError "expected codec")
  return ([⟨name.toNat, (rest.take n.toNat).map Int.toNat, dec == 1, cfg == 1, fails == 1⟩],
    rest.drop n.toNat)

private def codecsInput : Nat → List Int → IO (List Codec × List Int)
  | 0, tokens => pure ([], tokens)
  | n + 1, tokens => do
    let (current, rest) ← codecInput tokens
    let (tail, data) ← codecsInput n rest
    return (current ++ tail, data)

private def textNumbers (xs : List Nat) : String := String.intercalate "," (xs.map toString)

private def outcome (v : DecodeOutcome) : String :=
  s!"{v.name}:{v.failure}:{textNumbers v.consumed}"

def main : IO Unit := runTuple fun row => do
  let peek :: failure :: n :: matchLen :: testSize :: tail := row
    | throw (IO.userError "expected dispatch profile")
  let (records, data) ← codecsInput n.toNat tail
  let codecs := records.foldl registerFormat []
  let magic := (data.take matchLen.toNat).map Int.toNat
  let payload := (data.drop matchLen.toNat).map Int.toNat
  let testBytes := payload.take testSize.toNat
  let failLength := if peek == 1 && failure ≥ 0 then some failure.toNat else none
  let (trace, selected) := sniff codecs payload failLength
  let registered := textNumbers (codecs.map (·.name))
  let chosen := (selected.map (·.name)).getD 0
  return s!"{registered} | {asReader (peek == 1)} | {matchMagic magic testBytes} | {textNumbers trace}:{chosen} | {outcome (decodeImage codecs payload failLength)} | {outcome (decodeConfig codecs payload failLength)}"
