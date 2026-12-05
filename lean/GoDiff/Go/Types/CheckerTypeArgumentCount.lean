import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerTypeArgumentCount

open GoLean.Go.Types.CheckerTypeArgumentCount

def main : IO Unit := runTuple fun row => do
  let checker :: position :: want :: got :: codePoints := row
    | throw (IO.userError "incomplete type argument count profile")
  let name := String.ofList (codePoints.map (Char.ofNat ∘ Int.toNat))
  return match validateTArgLen (checker == 1) position.toNat name want.toNat got.toNat with
  | .valid => "ok"
  | .diagnostic p msg => s!"WrongTypeArgCount@{p}: {msg}"
  | .panic msg => s!"panic: {msg}"
