import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.IsEmptyTree

open GoLean.Text.Template.Parse

mutual
  private def readNode : Nat → List Int → IO (EmptyTreeNode × List Int)
    | 0, _ => throw (IO.userError "tree input depth exhausted")
    | fuel + 1, input => do
      let code :: rest := input | throw (IO.userError "missing tree node code")
      match code with
      | 0 => return (.nilInterface, rest)
      | 1 => return (.comment, rest)
      | 2 =>
        let count :: bytes := rest | throw (IO.userError "missing text length")
        return (.text (some ((bytes.take count.toNat).map (fun n => BitVec.ofNat 8 n.toNat))),
          bytes.drop count.toNat)
      | 3 =>
        let count :: args := rest | throw (IO.userError "missing list length")
        let (children, rest) ← readChildren fuel count.toNat args
        return (.list (some children), rest)
      | 4 => return (.action, rest)
      | 5 => return (.ifNode, rest)
      | 6 => return (.range, rest)
      | 7 => return (.template, rest)
      | 8 => return (.withNode, rest)
      | 9 => return (.text none, rest)
      | 10 => return (.list none, rest)
      | 11 => return (.unsupported, rest)
      | _ => throw (IO.userError "unexpected tree node code")
  termination_by fuel _ => fuel

  private def readChildren : Nat → Nat → List Int → IO (EmptyTreeChildren × List Int)
    | _, 0, input => pure (.nil, input)
    | 0, _ + 1, _ => throw (IO.userError "tree input depth exhausted")
    | fuel + 1, count + 1, input => do
      let (first, rest) ← readNode fuel input
      let (children, rest) ← readChildren fuel count rest
      return (.cons first children, rest)
  termination_by fuel _ _ => fuel
end

def main : IO Unit := runTuple fun row => do
  let (node, remaining) ← readNode (row.length + 1) row
  if !remaining.isEmpty then throw (IO.userError "unexpected trailing tree data")
  return (isEmptyTree node).elim "panic" toString
