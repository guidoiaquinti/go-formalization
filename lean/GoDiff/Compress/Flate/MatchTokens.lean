import GoLean.Compress.Flate.TokenState
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate

private def startHist (entries : List (Nat × UInt16)) (index : Nat) : UInt16 :=
  ((entries.find? (fun entry => entry.1 == index)).map Prod.snd).getD 0

private def sparse (cells : List UInt16) : String :=
  String.intercalate "," (cells.zipIdx.filterMap fun (v, i) =>
    if v == 0 then none else some s!"{i}={v.toNat}")

private def stateWire (t : TokenState) (indices : List Nat) : String :=
  let hist := [sparse ((List.range 256).map t.literalHist), sparse ((List.range 32).map t.extraHist),
    sparse ((List.range 32).map t.offsetHist)]
  let cells := String.intercalate "," (indices.map fun i => toString (t.backing i).toNat)
  s!"{t.n.toNat},{t.nFilled};{String.intercalate ";" hist};{cells}"

private def tablesWire (h : IndexedTables) : String :=
  s!"{h.panic},{h.literalCount},{h.offsetCount};{sparse h.literals};{sparse h.offsets}"

def main : IO Unit := runTuple fun row => do
  let n :: filled :: len :: off :: long :: li :: lc :: ex :: ec :: oi :: oc :: prior :: ni :: rest := row
    | throw (IO.userError "expected match token fixture")
  let input := (rest.take ni.toNat).map (fun word => BitVec.ofNat 32 word.toNat)
  let indices := (rest.drop ni.toNat).map Int.toNat
  let init : TokenState := ⟨UInt16.ofNat n.toNat, filled, startHist [(li.toNat, UInt16.ofNat lc.toNat)],
    startHist [(ex.toNat, UInt16.ofNat ec.toNat)], startHist [(oi.toNat, UInt16.ofNat oc.toNat)],
    fun i => if indices.contains i then UInt32.ofNat (0xabcd0000 + i) else 0⟩
  let w := UInt32.ofNat off.toNat
  let add := tokensAddMatch init (UInt32.ofNat len.toNat) w
  let longer := tokensAddMatchLong init long w
  let indexed := tokensIndexTokens init input
  let fresh := indexTokens input
  return String.intercalate "|" [
    stateWire add indices, stateWire longer indices, stateWire indexed indices, stateWire fresh indices,
    tablesWire (writerIndexTokens init (UInt16.ofNat prior.toNat)),
    tablesWire (writerIndexTokens indexed (UInt16.ofNat prior.toNat))]
