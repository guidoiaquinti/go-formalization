import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.OnePassSupport

open GoLean.Regexp.OnePassSupport

private def words {α : Type} [ToString α] (xs : List α) : String :=
  "[" ++ String.intercalate "," (xs.map toString) ++ "]"

private def render (m : Machine) : String :=
  s!"{m.inputs.bytes} {m.inputs.reader} {m.inputs.text} {m.inputs.position} {if m.inputs.atEnd then 1 else 0} {words m.captures}"

def main : IO Unit := runTuple fun row => do
  let hit :: bytes :: reader :: text :: count :: leftPC :: rightPC :: leftLen :: rightLen :: rest := row
    | throw (IO.userError "expected merge, pool and quote fixture")
  let left := rest.take leftLen.toNat
  let right := (rest.drop leftLen.toNat).take rightLen.toNat
  let payload := (rest.drop (leftLen.toNat+rightLen.toNat)).map Int.toNat
  let original : Machine := ⟨⟨bytes, text.toNat, reader.toNat, 7, true⟩,
    (List.range count.toNat).map Int.ofNat⟩
  let (found, state) := newOnePassMachine (if hit = 1 then some original else none)
  let merged := match mergeRuneSets left right leftPC.toNat rightPC.toNat with
    | .error _ => "panic"
    | .ok (runes, targets) => s!"{words runes} {words targets}"
  return s!"{merged} | {if found then 1 else 0} {render state} | {render (freeOnePassMachine original)} | {words (quote payload)}"
