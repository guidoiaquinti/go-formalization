import GoLean.Compress.Flate.ReaderLifecycle
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.ReaderLifecycle

private def nums (ns : List Nat) : String := String.intercalate "," (ns.map toString)

private def stateReceipt (s : State) : String :=
  let b := s.transient
  let dims := [s.source,s.buffer,s.buffered,if s.buffer == 0 then 0 else 4096]
  let window := [s.window.cursor,s.window.cursor,if s.window.full then 1 else 0]
  let other := [b.offset,b.bitWord,b.bitWidth,b.stepState,if b.final then 1 else 0,b.error]
  String.intercalate ";" [nums dims, toString s.initialStep, nums s.bitStorage, nums window, nums s.window.cells,
    nums other, nums b.output, nums b.temp, nums b.huffman, nums b.copy]

def main : IO Unit := runTuple fun row => do
  let [old,current,len1,salt1,len2,salt2,status] := row.map Int.toNat
    | throw (IO.userError "expected reader lifecycle row")
  let fresh := newReader old
  let seed := newReaderDict old ⟨len1,salt1⟩
  let dirty := { seed with
                 initialStep := false, bitStorage := [21,25],
                 buffered := if old == 1 then 4 else 0,
                 window := { seed.window with cells := [131,132,133,134,135] },
                 transient := ⟨17,123456,11,4,true,status,[1,2],[4,3,2,1],[7,8,1,1],[300,273]⟩ }
  let changed := makeReader dirty current
  let resetState := reset dirty current ⟨len2,salt2⟩
  return String.intercalate "|" [stateReceipt fresh,stateReceipt seed,stateReceipt changed,
    stateReceipt resetState,toString (close dirty)]
