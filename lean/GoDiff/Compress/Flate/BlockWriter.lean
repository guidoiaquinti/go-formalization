import GoLean.Compress.Flate.CompressorBlock
import GoDiff.Compress.Flate.BlockReport
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open BlockWriter

open GoDiff.Compress.Flate.BlockReport

private def describeTokens (t : TokenState) : String :=
  let summarize := fun n f => (List.range n).map (fun i => (f i : UInt16).toNat)
  s!"{t.n.toNat}:{t.nFilled}:" ++
    toString (digestWords ((List.range t.n.toNat).map (fun i => (t.backing i).toNat) ++
       summarize 256 t.literalHist ++ summarize 32 t.extraHist ++ summarize 32 t.offsetHist))

private def makeInput (n seed pattern : Nat) (matchesOn : Bool) : TokenState × Bytes := Id.run do
  let mut literals := Array.replicate 256 (0 : UInt16)
  let mut extras := Array.replicate 32 (0 : UInt16)
  let mut offsets := Array.replicate 32 (0 : UInt16)
  let mut words := #[]
  let mut output := #[]
  for i in [:n] do
    if matchesOn && i%5 == 4 then
      let len := 3+(seed+i*7)%34
      let distance := 1+(seed+i*11)%output.size
      let off := distance-1
      let oc := offsetCode off
      let lc := lengthCode (BitVec.ofNat 8 (len-3))
      let token := 1073741824 + ((len-3) <<< 22) + (oc <<< 16) + off
      words := words.push (UInt32.ofNat token)
      extras := extras.modify (lc+1) (·+1)
      offsets := offsets.modify oc (·+1)
      for _ in [:len] do
        output := output.push output[output.size-distance]!
    else
      let b := byteAt seed pattern i
      words := words.push (UInt32.ofNat b)
      literals := literals.modify b (·+1)
      output := output.push b
  return (⟨UInt16.ofNat n,Int.ofNat (seed%40),fun i => literals[i]?.getD 0,
    fun i => extras[i]?.getD 0,fun i => offsets[i]?.getD 0,fun i => words[i]?.getD 0⟩,output)

private def makeBytes (n seed pattern : Nat) : Bytes :=
  (Array.range n).map (byteAt seed pattern)

def main : IO Unit := runTuple fun row => do
  let [op,prior,pattern,size,seed,flags,penalty,sink,fused] := row |
    throw (IO.userError "expected flate block fixture")
  let has := fun bit : Nat => flags.toNat &&& bit != 0
  let s := fresh sink.toNat penalty.toNat
  let s := if sink == 4 then { s with core := { s.core with error := 2 } } else s
  let s :=
    if prior == 1 then
      let (tokens,_) := makeInput 251 (seed.toNat%5+65) 2 (has 16)
      (writeBlockDynamic s tokens false none false (fused != 0)).1
    else if prior == 2 then
      writeBlockHuff s false (some (makeBytes 1031 (seed.toNat%5+65) 2)) false
    else s
  let before := s!"{s.core.previous}:{s.wroteHuffman}"
  if op == 2 then
    let input := if has 4 then some (makeBytes size.toNat seed.toNat pattern.toNat) else none
    let s := writeBlockHuff s (has 1) input (has 2)
    return before ++ "|" ++ receipt s
  let (tokens,data) := makeInput size.toNat seed.toNat pattern.toNat (has 8)
  if op == 3 || op == 4 then
    let start : Int := if has 4 then 1 else Int.ofNat (data.size + 2)
    let write := if op == 3 then compressorWriteBlock else compressorWriteBlockSkip
    let (start, err, s, tokens) :=
      write s tokens (#[0] ++ data) start
        (if size == 0 then (if !has 1 && has 2 then -1 else 0) else Int.ofNat (data.size + 1)) (has 1) (has 2) (fused != 0)
    return before ++ "|" ++ receipt s ++ "|" ++ describeTokens tokens ++ s!"|{start}:{err}"
  let input := if has 4 then some data else none
  let (s,tokens) :=
    if op == 1 then writeBlockDynamic s tokens (has 1) input (has 2) (fused != 0)
    else writeBlock s tokens (has 1) input
  return before ++ "|" ++ receipt s ++ "|" ++ describeTokens tokens
