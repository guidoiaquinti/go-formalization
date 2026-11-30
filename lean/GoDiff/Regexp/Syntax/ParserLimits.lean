import GoLean.Regexp.Syntax.ParserLimits
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ParserLimits

private def nodes : Nat → List Int → List Node × List Int × List Int
  | 0, _ => ([], [], [])
  | count+1, op :: runes :: minimum :: maximum :: size :: height :: arity :: rest =>
    let children := (rest.take arity.toNat).map Int.toNat
    let (tail, sizes, heights) := nodes count (rest.drop arity.toNat)
    (⟨op.toNat,runes.toNat,minimum,maximum,children⟩ :: tail,size::sizes,height::heights)
  | _, _ => ([], [], [])

private def showCache : Option Cache → String
  | none => "-"
  | some cache => String.intercalate "," (cache.toList.map toString)

private def describe (parser : Parser) : String :=
  s!"{parser.repeats};{showCache parser.sizes};{showCache parser.heights}"

private def checked (result : Outcome) : String := result.issue ++ ":" ++ describe result.state

def main : IO Unit := runTuple fun row => do
  let allocations :: runes :: repeats :: hasSizes :: hasHeights :: force :: root :: depth :: count :: raw :=
    row | throw (IO.userError "expected regexp parser limits row")
  let stack := (raw.take depth.toNat).map Int.toNat
  let (trees, sizes, heights) := nodes count.toNat (raw.drop depth.toNat)
  let sizeMap := if hasSizes == 1 then some sizes.toArray else none
  let heightMap := if hasHeights == 1 then some heights.toArray else none
  let model : Parser := ⟨trees.toArray, stack, allocations.toNat, runes.toNat, repeats, sizeMap, heightMap⟩
  let id := root.toNat
  let (size, sized) := calcSize model id (force == 1)
  let (height, raised) := calcHeight model id (force == 1)
  return String.intercalate "|" [s!"{size}:{describe sized}", s!"{height}:{describe raised}",
    checked (checkSize model id), checked (checkHeight model id), checked (checkLimits model id)]
