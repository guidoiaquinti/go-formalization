import GoLean.Go.Types.PackageFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.PackageFormat

private def graph (mask : Nat) : Array Package :=
  let active := fun (edges : List (Nat × Nat)) => (edges.filter fun (bit, _) => mask.testBit bit).map Prod.snd
  #[⟨"root","demo/root",active [(0,1),(1,4),(2,3)]⟩,
    ⟨"dup","lib/one",active [(3,3),(4,2)]⟩,
    ⟨"dup","lib/two",active [(6,0)]⟩,
    ⟨"solo","lib/solo",active [(5,2)]⟩,
    ⟨"dup","lib/one",[]⟩, ⟨"","",[]⟩]

private def describe (cache : ImportCache) : String :=
  let seen := String.intercalate "," ((cache.seen.mergeSort (· ≤ ·)).map toString)
  let paths := cache.paths.map fun (name,path) => name ++ "=" ++ path
  let paths := String.intercalate "," (paths.mergeSort (fun a b => decide (a ≤ b)))
  s!"{seen}:{paths}"

def main : IO Unit := runTuple fun row => do
  let [op, mask, query, mode] := row | throw (IO.userError "invalid package format fixture")
  let g := graph mask.toNat
  let pkg := g[query.toNat]?
  match op with
  | 0 =>
    let cache := if mode == 0 then {} else markImports g 4 {}
    return describe (markImports g query.toNat cache)
  | 1 =>
    let cache := if mode == 0 then none else some (markImports g 0 {})
    let (q,next) := qualifier g 0 query.toNat cache
    return s!"{q}|{(next.map describe).getD "-"}"
  | 2 =>
    let qualified := if mode == 0 then none else some (if mode == 1 then "custom" else "")
    let (text,calls) := packagePrefix pkg qualified
    return s!"{text}|{calls}"
  | _ =>
    let package := if query == 0 then 0 else 1
    let q := if mode == 0 then none else some (qualifier g 0 package none).1
    let packageText := (packagePrefix g[package]? q).1
    let text := match query with
      | 0 | 1 => "*" ++ packageText ++ "N"
      | 2 => "*T"
      | 3 => "*A"
      | 7 => packageText ++ "P"
      | _ => ""
    return (interfacePtrError (query < 4 || query == 7) (query == 2 || query == 3) text).getD "panic"
