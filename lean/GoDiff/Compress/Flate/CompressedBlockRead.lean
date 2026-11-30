import GoLean.Compress.Flate.CompressedBlockRead
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open GoLean.Compress.Flate.CompressedBlockRead

private def nums (values : List Nat) : String := String.intercalate "," (values.map toString)

private def changed (base : Nat) (values : Array Nat) : String :=
  String.intercalate "," (values.toList.zipIdx.filterMap fun (value,index) =>
    if value == base then none else some s!"{index}={value}")

private def bytes (values : List (BitVec 8)) : String := nums (values.map BitVec.toNat)

private def receipt (r : Reader) (seeded : Bool) : String :=
  let h := r.tables
  let b := h.input
  let fields := [b.bits.toNat,b.width,b.offset,b.stored,b.attempts,
    if r.final then 1 else 0,r.step,r.stepState,r.active,r.copyLen,r.copyDist]
  let window := [r.window.read,r.window.written,if r.window.full then 1 else 0]
  let tables := [h.literal.minimum,h.distance.minimum,h.literal.linkMask,h.distance.linkMask]
  String.intercalate ";" [nums fields, nums b.pending, nums window, bytes r.window.backing,
    bytes r.output, bytes r.header, nums tables,
    changed (if seeded then 11 else 0) h.lengths, changed (if seeded then 5 else 0) h.codeLengths]

def main : IO Unit := runTuple fun row => do
  let bits :: width :: offset :: failure :: sticky :: seed :: mode :: final :: stepState ::
    copyLen :: copyDist :: chunk :: size :: rd :: wr :: full :: outLen :: blockLen :: raw := row
    | throw (IO.userError "expected compressed block row")
  let args := raw.map Int.toNat
  let window := (args.take size.toNat).map (BitVec.ofNat 8)
  let args := args.drop size.toNat
  let output := (args.take outLen.toNat).map (BitVec.ofNat 8)
  let args := args.drop outLen.toNat
  let block := args.take blockLen.toNat
  let direct := args.drop blockLen.toNat
  let input : HuffmanDecoding.Buffer := ⟨← wordInput 32 bits,width.toNat,offset.toNat,block,
    if failure == 1 then .eof else .other 2,sticky.toNat,0⟩
  let seeded := seed != 0
  let active := mode.toNat
  let (l,d) := if active == 2 || seeded then
      let literal := (Array.replicate 258 0).set! 65 2 |>.set! 66 2 |>.set! 256 2 |>.set! 257 2
      ((HuffmanDecoding.init {} literal.toList).2, (HuffmanDecoding.init {} [1,1]).2)
    else ({}, {})
  let state : HuffmanHeader.State := ⟨input,Array.replicate 316 (if seeded then 11 else 0),
    Array.replicate 19 (if seeded then 5 else 0),l,d⟩
  let dict : DictionaryState := ⟨window,size.toNat,rd.toNat,wr.toNat,full != 0,true⟩
  let r : Reader := ⟨state,dict,chunk.toNat,[7,8,9,10],output,final != 0,4,stepState.toNat,
    active,copyLen.toNat,copyDist.toNat⟩
  let directState := { r with tables := { r.tables with input := { input with pending := direct } } }
  return receipt (huffmanBlock directState) seeded ++ "|" ++ receipt (nextBlock r) seeded
