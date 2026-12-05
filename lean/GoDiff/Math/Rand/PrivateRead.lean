import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.PrivateRead

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let kind :: seed :: position :: value :: count :: prior :: replies := row
    | throw (IO.userError "incomplete private read profile")
  let source : ReadSource := match kind with
    | 1 => .rng (newSource seed)
    | 2 => .absent
    | 3 => .nilRng
    | _ => .scripted replies 0
  let pos := if kind == 4 then none else some position.toNat
  let val := if kind == 5 then none else some value
  let result := privateRead source pos val (List.replicate count.toNat (UInt8.ofNat prior.toNat))
  let source := match result.source with
    | .scripted _ calls => toString calls
    | .rng state => s!"{state.tap},{state.feed},{(state.vector[state.feed]?.getD 0).toNat}"
    | _ => "-"
  let render {α : Type} [ToString α] (value : Option α) := (value.map toString).getD "-"
  return String.intercalate ":" [render result.count,
    String.intercalate "," (result.output.map (toString ∘ UInt8.toNat)),
    render result.position, render result.value, source]
