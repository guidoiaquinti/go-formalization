import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerChannelElement

open GoLean.Go.Types.CheckerChannelElement

private def readTerms : List Int → Option (List Term)
  | [] => some []
  | dir :: element :: rest => do
    let tail ← readTerms rest
    let term := match dir with
      | 0 => Term.channel .both element.toNat
      | 1 => .channel .send element.toNat
      | 2 => .channel .receive element.toNat
      | _ => .nonChannel
    return term :: tail
  | _ => none

private def causeLabel : Cause → String
  | .noSpecific => "no-specific"
  | .nonChannel => "non-channel"
  | .sendOnly => "send-only"
  | .receiveOnly => "receive-only"
  | .elementMismatch => "element"

def main : IO Unit := runTuple fun row => do
  let op :: pos :: rest := row | throw (IO.userError "incomplete channel operation profile")
  let some terms := readTerms rest | throw (IO.userError "incomplete channel terms")
  let r := checkerChanElem (if op == 0 then .send else .receive) pos.toNat terms
  return match r with
    | .ok elem => s!"elem:{elem}"
    | .error d => s!"{if d.operation == .send then "send" else "receive"}:{causeLabel d.cause}@{d.position}"
