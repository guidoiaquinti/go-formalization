import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Go.Internal.Mvs.ErrorOverride

open GoLean.Cmd.Go.Internal.Mvs

private def moduleOf (id : Int) : ErrorModule :=
  ([⟨"", ""⟩, ⟨"main.example/mod", ""⟩, ⟨"a.example/mod", "v1.0.0"⟩,
    ⟨"b.example/mod", "v2.0.0"⟩, ⟨"a.example/mod", "v2.0.0"⟩,
    ⟨"a.example/mod", ""⟩][id.toNat]?).getD ⟨"", ""⟩

private def causeOf (id : Int) : Option BuildCause :=
  let message := "failure: é\nline"
  let plain := BuildCause.plain message
  let invalid := BuildCause.invalid "v1.0.0" false message
  let pseudo := BuildCause.invalid "v2.0.0" true message
  match id with
  | 0 => none
  | 1 => some plain
  | 2 => some (.module (moduleOf 2) plain)
  | 3 => some (.module (moduleOf 5) plain)
  | 4 => some (.module (moduleOf 4) invalid)
  | 5 => some (.module (moduleOf 2) pseudo)
  | 6 => some (.wrapped "wrapper" (.module (moduleOf 2) plain))
  | _ => some invalid

private def wire (value : String) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (value.toUTF8.data.toList.flatMap fun b => [digit (b.toNat / 16), digit (b.toNat % 16)])

private def describe (m : ErrorModule) : String := s!"{wire m.path}:{wire m.version}"

private def listOf (mode : Int) : Option (List ErrorModule) :=
  if mode < 0 then none else some (([2,3].take mode.toNat).map moduleOf)

def main : IO Unit := runTuple fun row => do
  let op :: args := row | throw (IO.userError "expected operation")
  if op = 1 then
    let [target, query, own, delegated, failing] := args | throw (IO.userError "expected override profile")
    let ((found, failed), called) := overrideRequired (moduleOf target) (moduleOf query) (listOf own)
      (fun _ => (listOf delegated, failing == 1))
    let data := match found with
      | none => "-"
      | some mods => "[" ++ String.intercalate "," (mods.map describe) ++ "]"
    return s!"{data} {if failed then 1 else 0} {if called then 1 else 0}"
  let mode :: causeCode :: count :: rest := args | throw (IO.userError "expected error profile")
  let cause := causeOf causeCode
  let path := (rest.take count.toNat).map moduleOf
  let state := if mode = -2 then some (BuildErrorState.mk cause []) else
    newBuildListError cause path (fun index _ _ => mode ≥ 0 && mode.toNat.testBit index)
  match state with
  | none => return "new-panic"
  | some state =>
    let message := (buildListErrorError state).map wire |>.getD "panic"
    let owner := describe (buildListErrorModule state)
    let underlying := (buildListErrorUnwrap state).map (wire ∘ BuildCause.display) |>.getD "-"
    let chain := state.stack.map fun (m,reason) => s!"{describe m}:{wire reason}"
    let calls := if mode < 0 then 0 else path.length - 1
    return s!"{owner} {underlying} [{String.intercalate "," chain}] {calls} {message}"
