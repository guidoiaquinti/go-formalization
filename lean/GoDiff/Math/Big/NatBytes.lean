import GoLean.Math.Big.NatBytes
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage)
open GoLean.Math.Big.NatBytes
open GoLean.Math.Big.NatMul (words pack)

def main : IO Unit := runTuple fun row => do
  let [width,x,n,dst,cap,len,nilFlag,byteLength,payload,outputLength,output] := row
    | throw (IO.userError "expected byte-storage arguments")
  let w := width.toNat
  let state : NatStorage w := ⟨words w cap.toNat dst.toNat,len.toNat,nilFlag != 0⟩
  let c := natBytes w (words w n.toNat x.toNat) (encodeBE outputLength.toNat output.toNat)
  let source := encodeBE byteLength.toNat payload.toNat
  let d := natSetBytes state source
  let index := match c.index with | none => "panic" | some n => toString n
  let code := fun b : Bool => if b then 1 else 0
  let backing := d.slice.backing
  let old := if d.reused then backing else state.backing
  let word := bigEndianWord w (encodeBE (max byteLength.toNat (w/8)) payload.toNat)
  return s!"{index}:{decodeBE c.contents}|{d.slice.length}:{backing.length}:{code d.slice.nilSlice}:{code d.reused}:{pack backing}:{pack old}|{word}"
