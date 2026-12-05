import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.BlockReader

open GoLean.Image.Gif

private def bytesText (data : List Nat) : String := String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let size :: rest := row | throw (IO.userError "expected input length")
  let data := (rest.take size.toNat).map Int.toNat
  let operations := rest.drop size.toNat
  let start : BlockReader := {input := data}
  let (rows, _) := operations.foldl (fun (rows, state) op =>
    let (value, err, next) :=
      if op == -1 then
        let (byte, err, next) := blockReaderReadByte state
        (toString byte, err, next)
      else if op == -2 then
        let next := blockReaderFill state
        ("", next.err, next)
      else if op == -3 then
        let (err, next) := blockReaderClose state
        ("", err, next)
      else
        let (bytes, err, next) := blockReaderRead state op.toNat
        (bytesText bytes, err, next)
    (s!"{value}:{err}:{next.i}:{next.j}:{next.input.length}" :: rows, next)) (([] : List String), start)
  let (full, fullErr, fullRest) := readFull data 3
  let (byte, byteErr, byteRest) := readByte data
  let direct := s!"{bytesText full}:{fullErr}:{fullRest.length}|{byte}:{byteErr}:{byteRest.length}"
  return String.intercalate "|" (direct :: rows.reverse)
