import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.PackageSetImports

open GoLean.Go.Types.PackageSetImports
open GoLean.Go.Types.PackageImports (ImportView)

private def view (bias : Nat) (start stop limit : Int) : Option ImportView :=
  if start < 0 then none
  else some ⟨(limit - start).toNat,
    (List.range (stop - start).toNat).map fun i => bias + start.toNat + i⟩

private def rendered (state : PackageState Nat) : String :=
  let imports := match state.imports with
    | none => "nil"
    | some values => String.intercalate "," ((values.capacity :: values.packages).map toString)
  s!"{state.metadata}:{imports}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [-2] =>
    return match packageSetImports (α := Nat) none (view 11 0 4 4) with
    | .error () => "panic"
    | .ok state => rendered state
  | [tag, start₁, stop₁, limit₁, start₂, stop₂, limit₂] =>
    let initial := some ⟨tag.toNat, none⟩
    let first := view 11 start₁ stop₁ limit₁
    let second := view 21 start₂ stop₂ limit₂
    match packageSetImports initial first with
    | .error () => throw (IO.userError "unexpected first-call panic")
    | .ok one =>
      match packageSetImports (some one) second with
      | .error () => throw (IO.userError "unexpected second-call panic")
      | .ok two => return s!"{rendered one};{rendered two}"
  | _ => throw (IO.userError "expected nil receiver or two slice descriptions")
