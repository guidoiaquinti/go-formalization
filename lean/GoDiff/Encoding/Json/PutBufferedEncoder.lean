import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PutBufferedEncoder

def main : IO Unit := runTuple fun row => do
  let [entry, cap, aux, len, strikes, prev] := row | throw (IO.userError "expected six fields")
  let opt := fun (i : Int) => if i < 0 then none else some i.toNat
  let render := fun (o : Option Nat) => (o.map Int.ofNat).getD (-1)
  let put := if entry == 0 then GoLean.Encoding.Json.putBufferedEncoder
    else GoLean.Encoding.Json.exportPutBufferedEncoder
  let r := put (opt cap) (opt aux) len.toNat strikes.toNat prev.toNat
  return s!"{render r.output} {render r.scratch} {r.strikes} {r.previousLength}"
