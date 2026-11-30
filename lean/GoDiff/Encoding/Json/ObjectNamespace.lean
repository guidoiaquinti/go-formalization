import GoLean.Encoding.Json.ObjectNamespace
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.ObjectNamespace

private def viewBytes (bytes : Bytes) : String := String.intercalate "," (bytes.map toString)

private def hashBytes (n : UInt64) (bytes : Bytes) : UInt64 :=
  bytes.foldl (fun h b => 1099511628211*h ^^^ b.toUInt64) n

private def fnv : UInt64 := 14695981039346656037

private def view (s : Names) : String :=
  let digest := s.entries.foldl (fun h data => hashBytes (h ^^^ data.length.toUInt64) data) fnv
  let map := s.lookup.map fun keys =>
    s!"{keys.length}:{keys.foldl (fun (h : UInt64) data => h ^^^ hashBytes fnv data) 0}"
  s!"{s.entries.length}:{digest}:{map.getD "-"}"

private def cap (words : Option Nat) : String := (words.map toString).getD "nil"
private def caps (s : Names) : String := cap s.offsetCapacity ++ ":" ++ cap s.byteCapacity

private def name (n size : Nat) : Bytes :=
  (s!"{n}:").toUTF8.data.toList.map UInt8.toNat ++ List.replicate size (97+n%26)

private def initialized (count size seed : Nat) (mapping : Bool)
    (offsetCapacity byteCapacity : Int) : Names :=
  let entries := (List.range count).map fun i => name (i+seed) size
  ⟨entries,if mapping then some entries else none,
   if offsetCapacity < 0 then none else some offsetCapacity.toNat,
   if byteCapacity < 0 then none else some byteCapacity.toNat⟩

private def observeStack (s : Stack) : String :=
  String.intercalate "/" (s.active.map fun n => view n ++ "@" ++ caps n)

def main : IO Unit := runTuple fun row => do
  let op :: idx :: count :: size :: seed :: mapped :: offsetCapacity :: byteCapacity ::
    depth :: stackCapacity :: flag :: raw := row | throw (IO.userError "expected namespace fixture")
  let bytes ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let makeNames := fun n => initialized count.toNat size.toNat n (mapped != 0) offsetCapacity byteCapacity
  let ns := makeNames seed.toNat
  let capacity := if stackCapacity < 0 then none else some stackCapacity.toNat
  let s : Stack :=
    ⟨(List.range depth.toNat).map (fun i => makeNames (seed.toNat+i)),
     if stackCapacity > depth then [makeNames (seed.toNat+depth.toNat)] else [],capacity⟩
  let inserted := fun (ok,new) => s!"{ok}|{view new}"
  match op with
  | 0 =>
    let after := reset ns
    return view after ++ "|" ++ caps after
  | 1 => return toString (length ns)
  | 2 => return ((getUnquoted ns idx).map viewBytes).getD "panic"
  | 3 => return ((lastUnquoted ns).map viewBytes).getD "panic"
  | 4 => return inserted (insert ns bytes (flag != 0))
  | 5 => return ((insertQuoted ns bytes (flag != 0)).map inserted).getD "panic"
  | 6 => return inserted (insertUnquoted ns bytes)
  | 7 => return ((removeLast ns).map view).getD "panic"
  | 8 =>
    let after := stackReset s
    return observeStack after ++ "|" ++ cap after.capacity ++ "|" ++ observeStack (push after)
  | 9 => return observeStack (push s)
  | 10 => return ((last s).map fun n => view n ++ "@" ++ caps n).getD "panic"
  | _ => return ((pop s).map fun s => observeStack s ++ "|" ++ observeStack (push s)).getD "panic"
