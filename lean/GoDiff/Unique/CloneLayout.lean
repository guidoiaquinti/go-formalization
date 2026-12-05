import GoDiff.Math.Bits.Tuple
import GoLean.Unique.CloneLayout

open GoLean.Unique

def main : IO Unit := runTuple fun row => do
  let [kind,m,n,base,prior] := row.map Int.toNat
    | throw (IO.userError "expected unique clone layout")
  let inner : CloneType := .record [(0,.other),(8,.string),(24,.other)]
  let fields : List (Nat × CloneType) :=
    [(0,.other),(8,.array m 32 8 inner),(8+32*m,.array n 16 8 .string),
     (8+32*m+16*n,.other),(16+32*m+16*n,.other)]
  let size := 32+32*m+16*n
  let t := match kind with
    | 0 => none
    | 1 => some CloneType.string
    | 2 => some (.record fields)
    | 3 => some (.array n size 8 (.record fields))
    | _ => some .other
  let render := fun xs : List Nat => String.intercalate "," (xs.map toString)
  let a := buildStructCloneSeq fields base [prior]
  let b := buildArrayCloneSeq n size 8 (.record fields) base [prior]
  return s!"{render (makeCloneSeq t)}|{render a}|{render b}"
