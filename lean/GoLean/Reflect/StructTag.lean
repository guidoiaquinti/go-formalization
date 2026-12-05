import GoLean.Strconv.Unquote

namespace GoLean.Reflect.StructTag

private def scanValue (reversed : List Nat) : List Nat → Option (List Nat × List Nat)
  | 34 :: rest => some ((34 :: reversed).reverse, rest)
  | 92 :: escaped :: rest => scanValue (escaped :: 92 :: reversed) rest
  | [92] => none
  | b :: rest => scanValue (b :: reversed) rest
  | [] => none

private def nameByte (b : Nat) : Bool :=
  b > 32 && b != 58 && b != 34 && b != 127

private def lookupLoop (key : List Nat) : Nat → List Nat → Option (List Nat)
  | fuel+1, input =>
    let tag := input.dropWhile (· == 32)
    let name := tag.takeWhile nameByte
    if name.isEmpty then none else
      match tag.drop name.length with
      | 58 :: 34 :: rest =>
        match scanValue [34] rest with
        | some (quoted, remaining) =>
          if key = name then GoLean.Strconv.Unquote.unquote quoted else lookupLoop key fuel remaining
        | none => none
      | _ => none
  | 0, _ => none

/-- Go 1.27.0 src/reflect/type.go:1112–1164. Find the first named quoted
value and unquote it. Keep an empty present value distinct from a miss. -/
def lookup (tag key : List Nat) : Option (List Nat) :=
  lookupLoop key tag.length tag

/-- Go 1.27.0 src/reflect/type.go:1101–1104. Return only the value. -/
def get (tag key : List Nat) : List Nat :=
  (lookup tag key).getD []

theorem lookup_empty (key : List Nat) : lookup [] key = none := rfl

theorem get_missing (tag key : List Nat) (missing : lookup tag key = none) :
    get tag key = [] := by simp [get, missing]

end GoLean.Reflect.StructTag
