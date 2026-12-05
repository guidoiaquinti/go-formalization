import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AliasString

open GoLean.Go.Types.AliasString

private def argument (tag : Int) : String :=
  if tag = 0 then "int" else if tag = 1 then "[]string" else "*bool"

def main : IO Unit := runTuple fun row => do
  let id :: qualified :: mode :: values := row
    | throw (IO.userError "expected alias identity, qualification, mode and data")
  let path := if qualified = 0 then none else if qualified = 1 then some s!"example.test/p{id % 17}" else some ""
  let name := s!"Alias{id}"
  let params : List Parameter := if mode = 1 then values.zipIdx |>.map fun (tag, index) =>
    ⟨s!"T{index}", tag.toNat, if tag = 0 then "any" else "comparable"⟩
    else []
  let args := if mode = 2 then values.map argument else []
  return aliasString path name args params
