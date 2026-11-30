import GoLean.Encoding.Json.ObjectNameStack
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.ObjectNameStack

private def join (xs : List α) [ToString α] : String := String.intercalate "," (xs.map toString)
private def view (s : Names) : String := join s.ends ++ "/" ++ join s.unquoted
private def capacity (v : Int) : Option Nat := if v < 0 then none else some v.toNat
private def cap (v : Option Nat) : String := (v.map toString).getD "nil"

def main : IO Unit := runTuple fun row => do
  let op :: idx :: capEnds :: capBytes :: nEnd :: nLocal :: raw := row |
    throw (IO.userError "expected object name stack")
  let args := raw.drop nEnd.toNat
  let bytes ← args.mapM fun v => (·.toNat) <$> wordInput 8 v
  let s : Names := ⟨raw.take nEnd.toNat,bytes.take nLocal.toNat,capacity capEnds,capacity capBytes⟩
  let extra := bytes.drop nLocal.toNat
  let state := fun value : Option Names => (value.map view).getD "panic"
  match op with
  | 0 =>
    let new := reset s
    return s!"{view new}|{cap new.endsCapacity}|{cap new.bytesCapacity}"
  | 1 => return toString (length s)
  | 2 => return if ensureCopiedBuffer s then "ok" else "panic"
  | 3 => return ((getUnquoted s idx).map join).getD "panic"
  | 4 => return view (push s)
  | 5 => return state (replaceLastQuotedOffset s idx)
  | 6 => return state (replaceLastUnquotedName s extra)
  | 7 => return state (clearLast s)
  | 8 => return state (pop s)
  | _ => return ((copyQuotedBuffer s extra).map fun (new,remote) => view new ++ "|" ++ join remote).getD "panic"
