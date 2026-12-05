import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeFieldByNameFunc

open GoLean.Reflect.TypeFieldByNameFunc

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

private def graph (row : List Int) : IO (Array (List Field)) := do
  let count :: raw := row | throw (IO.userError "missing field graph")
  let (graph, tail) ← nodes count.toNat raw
  if !tail.isEmpty then throw (IO.userError "extra field input")
  return graph.toArray

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | 0 :: nilCallback :: points =>
      let name := String.ofList (points.map fun point => Char.ofNat point.toNat)
      pure (typeFieldByNameFunc (.other name) (if nilCallback == 1 then none else some (fun _ => true)))
    | 1 :: raw => pure (typeFieldByNameFunc (.struct (← graph raw)) none)
    | 2 :: size :: rest =>
      let matching := (rest.take size.toNat).map Int.toNat
      pure (typeFieldByNameFunc (.struct (← graph (rest.drop size.toNat))) (some matching.contains))
    | _ => throw (IO.userError "missing descriptor kind")
  return match result with
  | .error msg => "!" ++ msg
  | .ok none => "false"
  | .ok (some item) => render item
