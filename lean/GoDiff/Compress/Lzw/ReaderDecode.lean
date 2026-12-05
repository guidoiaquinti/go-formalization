import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Lzw.ReaderDecode
import GoLean.Compress.Lzw.ReaderState

open GoLean.Compress.Lzw

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def describe (s : Decoder) : String :=
  s!"{s.consumed} {s.width} {s.hi} {s.overflow} {s.last.getD 65535} {s.error} {bytes s.unread.toList}"

def main : IO Unit := runTuple fun row => do
  let op :: args := row | throw (IO.userError "expected operation")
  if op = 2 then
    let [source, order, width] := args | throw (IO.userError "expected constructor arguments")
    let s := newReader source.toNat order width
    return s!"{s.source} {s.implementation} {s.literalWidth} {s.width} {s.clear} {s.eof} {s.hi} {s.overflow} {s.last} {s.error}"
  let width :: request :: mode :: codes := args | throw (IO.userError "expected decoder arguments")
  let initial := Decoder.fresh width.toNat
  if op = 0 then return describe (readerDecode initial codes)
  let state := if mode == 1 then {initial with unread := #[7, 42], error := "closed"}
    else if mode == 2 then {initial with error := "closed"} else initial
  let (data, error, next) := readerRead state request.toNat codes
  return s!"{bytes data} {error} {describe next}"
