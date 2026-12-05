import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.QuantTables

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [length, size, a, b, seed] := row.map Int.toNat
    | throw (IO.userError "expected JPEG quantization input")
  let payload := (List.range 260).map fun i => (seed + 17*i + 3*i*i) % 256
  let split := if a / 16 == 1 then 129 else 65
  let data := (a :: (payload.take (split-1) ++ (b :: payload.drop split))).take size
  let input : ByteInput := ⟨#[],0,0,data⟩
  let state : QuantState := ⟨⟨input,0,0,0⟩,Array.replicate 128 165,Array.replicate 4 (Array.replicate 64 65536)⟩
  let (err,next) := processDQT state length
  let code := match err with
    | none => 0
    | some .shortInput => 1
    | some .badIndex => 2
    | some .badPrecision => 3
    | some .badLength => 4
  let input := next.bits.input
  let tables := next.tables.toList.map fun t =>
    if t[0]! == 65536 then "-"
    else hex (t.toList.flatMap fun word => [word / 256, word % 256])
  return s!"{code}|{input.cursor}|{input.buffer.size}|{input.remaining.length}|{hex next.scratch.toList}|{String.intercalate "|" tables}"
