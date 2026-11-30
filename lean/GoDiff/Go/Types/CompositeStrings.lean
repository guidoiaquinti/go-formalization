import GoLean.Go.Types.CompositeStrings
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.CompositeStrings

private def readText (n : Nat) (row : List Int) : String :=
  String.ofList ((row.take n).map (Char.ofNat ∘ Int.toNat))

private def decode : List Int → List Shape → Option Shape
  | [], [t] => some t
  | 0 :: k :: rest, stack =>
    let name := (["int", "bool", "string", "Pointer"] : List String)[k.toNat]?.getD "int"
    decode rest (.basic name :: stack)
  | 1 :: n :: rest, t :: stack => decode rest (.array n.toNat t :: stack)
  | 2 :: d :: rest, t :: stack => decode rest (.channel d.toNat t :: stack)
  | 3 :: rest, t :: k :: stack => decode rest (.mapping k t :: stack)
  | 4 :: rest, t :: stack => decode rest (.pointer t :: stack)
  | 5 :: rest, t :: stack => decode rest (.slice t :: stack)
  | 6 :: rest, stack => decode rest (.structure [] :: stack)
  | 7 :: named :: rest, t :: stack =>
    decode rest (.tuple [(if named == 0 then "" else "value",t), ("",.basic "bool")] :: stack)
  | 8 :: embedded :: n :: rest, t :: stack =>
    let tag := readText n.toNat rest
    decode (rest.drop n.toNat) (.structure [(if embedded == 0 then "field" else "int",embedded != 0,tag,t),
      ("Other",false,"",.basic "bool")] :: stack)
  | 9 :: rest, stack => decode rest (.tuple [] :: stack)
  | _, _ => none
termination_by row => row.length
decreasing_by
  all_goals simp_wf
  all_goals try simp only [List.length_drop]
  all_goals omega

private def output : Shape → String
  | .array n t => arrayString n t
  | .channel d t => chanString d t
  | .mapping k t => mapString k t
  | .pointer t => pointerString t
  | .slice t => sliceString t
  | .structure fields => structString fields
  | .tuple vars => tupleString vars
  | t => render 64 t

def main : IO Unit := runTuple fun row => do
  let some shape := decode row [] | throw (IO.userError "invalid composite type fixture")
  return output shape
