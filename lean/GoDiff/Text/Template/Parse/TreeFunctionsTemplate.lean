import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeFunctionsTemplate

open GoLean.Text.Template.Parse

private def decodeMap (name : List Nat) (code : Nat) : Option FunctionBindings :=
  if code == 0 then none
  else
    let category := code - 1
    let first := category / 5
    let other := category % 5
    let exact := if first == 0 then [] else [(name, decide (first >= 2))]
    let alternate := if other == 0 then [] else [(name ++ [0], decide (other >= 2))]
    some (exact ++ alternate)

def main : IO Unit := runTuple fun row => do
  let receiver :: pos :: line :: pipe :: nameSize :: rest := row | throw (IO.userError "expected tree profile")
  let name := (rest.take nameSize.toNat).map Int.toNat
  let maps := (rest.drop nameSize.toNat).map (decodeMap name ∘ Int.toNat)
  let tree := if receiver == 0 then none else some ⟨receiver.toNat, [], []⟩
  let lookup := parseTreeHasFunction (if receiver == 0 then none else some maps) name
  let pipe := if pipe == 0 then none else some pipe.toNat
  let first := parseTreeNewTemplate tree pos line name pipe 0
  let second := parseTreeNewTemplate tree pos line name pipe first.2
  let node := first.1
  let spelling := String.intercalate "," (node.name.map toString)
  let constructed := s!"{node.nodeType},{node.pos},{node.line},{node.tree.map TemplateNodeTree.identity |>.getD 0},{node.pipe.getD 0},{node.identity != second.1.identity}:{spelling}"
  return lookup.elim "panic" toString ++ "~" ++ constructed
