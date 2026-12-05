import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeMetaBuilder

open GoLean.Internal.Coverage.EncodeMeta

private def units : Nat → List Int → List (List Nat)
  | n+1, a :: b :: c :: d :: e :: _parent :: rest =>
    ([a,b,c,d,e].map Int.toNat) :: units n rest
  | _, _ => []

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let package :: name :: modulePath :: fn :: file :: literal :: count :: testWord :: rest := row
    | throw (IO.userError "expected builder fixture")
  let symbol := fun n : Int => if n = 0 then [] else [65+n.toNat]
  let desc : Descriptor := ⟨symbol fn, symbol file, units count.toNat rest, literal != 0⟩
  let h := h32 testWord.toNat
  let hash := hashFuncDesc desc
  let summary := hashDescriptor desc
  let start := newBuilder (symbol package) (symbol name) (symbol modulePath)
  let result := match start with
    | none => "invalid"
    | some state =>
      let (a, i) := addFunc state desc
      let (b, j) := addFunc a {desc with literal := !desc.literal}
      let table := String.intercalate "/" (b.table.entries.map wire)
      let funcs := String.intercalate "/" (b.functions.map wire)
      s!"{wire state.packageIDs} {i},{j} {table} {funcs} {wire (digest b.hashInput)}"
  return s!"{wire h} {wire hash} {wire summary} {result}"
