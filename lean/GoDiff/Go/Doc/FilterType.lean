import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterType

open GoLean.Go.Doc

mutual
  private def readType : Nat → List Int → IO (FilterTypeExpr × List Int)
    | fuel + 1, tag :: row => do
      if tag == 0 || tag == 16 then return (.ignored, row)
      if tag == 1 then return (.invalid, row)
      if tag == 12 || tag == 13 || tag == 14 || tag == 15 then
        let id :: row := row | throw (IO.userError "missing field-list identity")
        return (if tag == 12 || tag == 14 then .structureType id.toNat
          else .interfaceType id.toNat, row)
      if tag == 11 then
        let (typeParams, row) ← readParams fuel row
        let (params, row) ← readParams fuel row
        let (results, row) ← readParams fuel row
        return (.function typeParams params results, row)
      let (x, row) ← readType fuel row
      if tag == 6 || tag == 7 || tag == 9 then
        let (y, row) ← readType fuel row
        return (if tag == 9 then .map x y else .binary (tag == 6) x y, row)
      return (match tag with
        | 2 => .paren x
        | 3 => .star x
        | 4 => .unary true x
        | 5 => .unary false x
        | 8 => .array x
        | 10 => .channel x
        | _ => .ignored, row)
    | _, _ => throw (IO.userError "incomplete type")
  private def readParams : Nat → List Int → IO (FilterTypeParameters × List Int)
    | fuel + 1, tag :: row => do
      if tag == 0 then return (.empty, row)
      if tag == -1 then
        let (_, row) ← readParams fuel row
        return (.nilField, row)
      let (typ, row) ← readType fuel row
      let (rest, row) ← readParams fuel row
      return (.field typ rest, row)
    | _, _ => throw (IO.userError "incomplete parameters")
end

private structure FixtureWorld where
  filtered : List Nat
  marked : List Nat
  embedded : List Nat
  remembered : List Nat

private def fieldList : FilterTypeFieldList FixtureWorld := fun recv parent isInterface id state =>
  if id % 4 ≥ 2 then ⟨false, false, state⟩
  else if !recv && (isInterface || parent.isSome) then ⟨true, false, state⟩
  else
    ⟨false, true, {state with
      filtered := state.filtered ++ [id]
      embedded := if parent.isSome then state.embedded ++ [id] else state.embedded
      remembered := if isInterface then state.remembered ++ [id] else state.remembered}⟩

private def wire (ids : List Nat) : String := String.intercalate "," (ids.map toString)

def main : IO Unit := runTuple fun row => do
  let receiver :: parent :: raw := row | throw (IO.userError "missing filterType fixture")
  let (typ, rest) ← readType (raw.length + 1) raw
  if !rest.isEmpty then throw (IO.userError "extra type data")
  let initial : FixtureWorld := ⟨[], [], [], []⟩
  let result := filterType (receiver == 1) (if parent == 1 then some 1 else none) typ initial
    fieldList (fun id state => {state with marked := state.marked ++ [id]})
  return String.intercalate ":" [if result.panicked then "panic" else "ok",
    wire result.state.filtered, wire result.state.marked,
    wire result.state.embedded, wire result.state.remembered]
