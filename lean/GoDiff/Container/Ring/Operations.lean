import GoDiff.Math.Bits.Tuple
import GoLean.Container.Ring.Operations

open GoLean.Container.Ring

private def parseLinks : List Int → List Links
  | next :: prev :: rest => ⟨next.toNat, prev.toNat⟩ :: parseLinks rest
  | _ => []

private def render (nodes : List Links) (result : Option (Nat × LinkState)) : String :=
  match result with
  | none => "panic"
  | some (node, state) =>
    String.intercalate " " (toString node :: ((List.range nodes.length).flatMap fun i =>
      [toString (state (i+1)).next, toString (state (i+1)).prev]))

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: r :: s :: links =>
    let nodes := parseLinks links
    let state := fun i : Nat => if i == 0 then ⟨0, 0⟩ else nodes[i-1]?.getD ⟨0, 0⟩
    return render nodes (ringLink state r.toNat s.toNat)
  | 1 :: r :: count :: links =>
    let nodes := parseLinks links
    let state := fun i : Nat => if i == 0 then ⟨0, 0⟩ else nodes[i-1]?.getD ⟨0, 0⟩
    return render nodes (ringUnlink state r.toNat count)
  | 2 :: lazy :: stop :: values =>
    let after := ringDo values (lazy == 1) stop.toNat
    return String.intercalate " " ([toString after.panicked, toString after.initialized] ++
      after.calls.map toString)
  | _ => throw (IO.userError "invalid ring operations row")
