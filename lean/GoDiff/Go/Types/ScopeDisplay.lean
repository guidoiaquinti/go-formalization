import GoLean.Go.Types.ScopeDisplay
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ScopeDisplay

private def names := ["k","Ω","A","K","a","K","ω"]
private def queries := ["k","Ω","A","K","a","K","ω","B",""]
private def selected (mask : Nat) (n : Nat) : List Entry :=
  ((List.range n).filter mask.testBit).map fun i =>
    let name := names[i]!
    ⟨name, i + 1, s!"var {name} int"⟩

private def scopes (entries children : Nat) : Scope :=
  let grand : Scope := .node "@grand" "grand" (selected 4 7) []
  let first : Scope := .node "@first" "first" (selected 42 7) [grand]
  let second : Scope := .node "@second" "seconde é" (selected 16 7) []
  let cs := (if children.testBit 0 then [first] else []) ++ (if children.testBit 1 then [second] else [])
  .node "@root" "root" (selected entries 3) cs

private def render : Option String → String
  | none => "panic"
  | some s => String.intercalate "," (s.toUTF8.data.toList.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, mask, query, visible] =>
    return String.intercalate "," ((lookupIgnoringCase (selected mask.toNat 7) queries[query.toNat]!
        (visible != 0)).map toString)
  | [1, entries, children, depth, recurse] =>
    let root := scopes entries.toNat children.toNat
    return s!"{render (writeTo root depth (recurse != 0))}|{render (scopeString root)}"
  | _ => throw (IO.userError "invalid scope display row")
