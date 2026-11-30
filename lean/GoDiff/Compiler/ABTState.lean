import GoLean.Compiler.ABTState
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABTState

private def entries : List Int → List Entry
  | key :: data :: rest => (key,data.toNat) :: entries rest
  | _ => []

private def wire : Option Entry → String
  | none => "-2147483648:0"
  | some (key,data) => s!"{key}:{data}"

private def state (xs : List Entry) : String :=
  s!"{xs.length}:{String.intercalate "," (xs.map (fun e => wire (some e)))}"

def main : IO Unit := runTuple fun row => do
  let key :: data :: raw := row | throw (IO.userError "expected update and normalized tree")
  let t := entries raw
  let (old,inserted) := treeInsert key data.toNat t
  let copy := treeCopy t
  let (_,changedCopy) := treeInsert key data.toNat copy
  let (removed,deleted) := treeDelete key t
  let (lo,withoutLo) := treeDeleteMin t
  let (hi,withoutHi) := treeDeleteMax t
  let mut cursor := treeIterator t
  let mut calls := []
  for _ in List.range (t.length + 2) do
    let (entry,tail) := treeIteratorNext cursor
    calls := s!"{treeIteratorDone cursor}:{wire entry}" :: calls
    cursor := tail
  return String.intercalate "|" [s!"{old}/{state inserted}",
    s!"{state copy}/{state t}/{state changedCopy}",s!"{removed}/{state deleted}",
    s!"{wire lo}/{state withoutLo}",s!"{wire hi}/{state withoutHi}",
    String.intercalate "," calls.reverse]
