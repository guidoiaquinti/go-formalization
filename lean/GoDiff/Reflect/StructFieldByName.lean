import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.StructFieldByName

open GoLean.Reflect.StructFieldByName

open GoLean.Reflect.VisibleFields

private def fields : Nat → List Int → IO (List Field × List Int)
  | 0, raw => pure ([], raw)
  | n+1, name :: descriptor :: tag :: pkg :: offset :: anonymous :: child :: raw => do
    let item : Field := ⟨name.toNat, descriptor.toNat, tag.toNat, pkg.toNat, offset.toNat,
      anonymous == 1, if child < 0 then none else some child.toNat⟩
    let (tail, rest) ← fields n raw
    return (item :: tail, rest)
  | _, _ => throw (IO.userError "incomplete field input")

private def nodes : Nat → List Int → IO (List (List Field) × List Int)
  | 0, raw => pure ([], raw)
  | n+1, count :: raw => do
    let (head, afterHead) ← fields count.toNat raw
    let (tail, rest) ← nodes n afterHead
    return (head :: tail, rest)
  | _, _ => throw (IO.userError "incomplete graph")

private def render (item : Candidate) : String :=
  let f := item.field
  let path := String.intercalate "." (item.path.map toString)
  s!"{f.name}:{f.descriptor}:{f.tag}:{f.package}:{f.offset}:{f.anonymous}:{path}"

def main : IO Unit := runTuple fun row => do
  let query :: count :: raw := row | throw (IO.userError "invalid struct field name lookup")
  let (graph, tail) ← nodes count.toNat raw
  if !tail.isEmpty then throw (IO.userError "extra field input")
  return match structFieldByName graph.toArray query.toNat with
  | .error msg => "!" ++ msg
  | .ok none => "false"
  | .ok (some item) => render item
