import GoLean.Go.Types.ErrorViews
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ErrorViews

private def encode (result : Option String) : String :=
  match result with
  | none => "panic"
  | some msg => "ok" ++ String.join (msg.toList.map fun c => " " ++ toString c.toNat)

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: present :: line :: column :: count :: chars =>
    let filename := String.ofList ((chars.take count.toNat).map (Char.ofNat ∘ Int.toNat))
    let message := String.ofList ((chars.drop count.toNat).map (Char.ofNat ∘ Int.toNat))
    let p := if present == 0 then none else some ⟨filename, line, column⟩
    return encode (errorString p message)
  | 1 :: present :: index :: identity :: mode :: chars =>
    let message := String.ofList (chars.map (Char.ofNat ∘ Int.toNat))
    let cause := if mode == 0 then none else some ⟨identity.toNat, if mode == 3 then none else some message⟩
    let arg := if present == 0 then none else some ⟨index, cause⟩
    let identityResult :=
      match unwrap arg with
      | none => "panic"
      | some none => "nil"
      | some (some value) => toString value.identity
    return encode (argumentString arg) ++ "|" ++ identityResult
  | _ => throw (IO.userError "invalid go/types error-view fixture")
