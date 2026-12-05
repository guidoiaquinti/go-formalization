import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Mentions

open GoLean.Go.Types.Mentions

private def parse : Nat → List Int → IO (TypeTree × List Int)
  | 0, _ => throw (IO.userError "exhausted type tree")
  | _ + 1, 0 :: identity :: rest => pure (.leaf identity.toNat, rest)
  | fuel + 1, kind :: size :: rest => do
    let rec children : Nat → List Int → IO (TypeForest × List Int)
      | 0, raw => pure (.empty, raw)
      | count + 1, raw => do
        let (first, tail) ← parse fuel raw
        let (remaining, final) ← children count tail
        return (.cons first remaining, final)
    let (forest, tail) ← children size.toNat rest
    if kind == 1 then pure (.interface forest, tail)
    else if kind == 2 then pure (.union forest, tail)
    else throw (IO.userError "invalid type tree kind")
  | _, _ => throw (IO.userError "incomplete type tree")

def main : IO Unit := runTuple fun row => do
  let query :: raw := row | throw (IO.userError "missing query")
  let (tree, tail) ← parse raw.length raw
  if !tail.isEmpty then throw (IO.userError "extra type data")
  return toString (mentions tree query.toNat)
