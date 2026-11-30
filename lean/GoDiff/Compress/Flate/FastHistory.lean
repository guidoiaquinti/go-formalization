import GoLean.Compress.Flate.FastHistory
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.FastHistory

private def generated (size salt : Nat) : Array (BitVec 8) :=
  (Array.range size).map fun i => BitVec.ofNat 8 ((i % 251 + i / 251 * 7 + salt) % 256)

private def describe (h : History) : String :=
  let fingerprint := h.bytes.foldl (fun (a : UInt32) b => 16777619 * a ^^^ b.toNat.toUInt32) 2166136261
  s!"{h.capacity},{h.current},{h.bytes.size},{fingerprint}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,level] =>
    return ((newFastEnc level).map fun (tag,h) => s!"{tag}:{describe h}").getD "panic"
  | [1,capacity,size,current,count,salt] =>
    let history := ⟨generated size.toNat salt.toNat,capacity.toNat,current⟩
    return ((addBlock history (generated count.toNat (salt+101).toNat)).map fun (offset,h) =>
      s!"{offset}:{describe h}").getD "panic"
  | [2,capacity,size,current,salt] =>
    return describe (reset ⟨generated size.toNat salt.toNat,capacity.toNat,current⟩)
  | [3,handle] =>
    return ((getFastGen (if handle < 0 then none else some handle.toNat)).map toString).getD "nil"
  | op :: s :: t :: raw =>
    let values ← raw.mapM (wordInput 8)
    let result := if op == 4 then matchLenLimited s.toNat t.toNat values
                  else matchLenLong s.toNat t.toNat values
    return (result.map toString).getD "panic"
  | _ => throw (IO.userError "expected fast history fixture")
