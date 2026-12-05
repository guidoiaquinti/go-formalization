import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.FileAccess

open GoLean.Debug.ELF

private def sectionName (key : Int) : String :=
  if key = 0 then "" else if key = 1 then String.ofList [Char.ofNat 0] else s!".section{key}"

private def sectionsInput : List Int → IO (List (Option FileSection))
  | [] => pure []
  | name :: kind :: rest => do
    let tail ← sectionsInput rest
    return (if name < 0 then none else some ⟨sectionName name, kind.toNat⟩) :: tail
  | _ => throw (IO.userError "incomplete section")

private def closeReply : CloseReply → String
  | .success => "ok"
  | .failure => "error"
  | .panic => "panic"

private def closeTrace : Nat → Option (List CloseReply) → List String
  | 0, _ => []
  | n+1, current =>
    let state := fileClose current
    s!"{closeReply state.reply}:{state.called}:{state.pending.isSome}" ::
      closeTrace n state.pending

private def tagResult : Except Unit (Option Nat) → String
  | .error _ => "panic"
  | .ok none => "none"
  | .ok (some index) => toString index

def main : IO Unit := runTuple fun row => do
  let mode :: name :: kind :: payload := row | throw (IO.userError "expected ELF file profile")
  let pending : Option (List CloseReply) := match mode with
    | 1 => some []
    | 2 => some [.failure]
    | 3 => some [.panic]
    | 4 => some [.panic, .failure]
    | 5 => some [.panic, .panic, .panic, .panic]
    | _ => none
  let sections ← sectionsInput payload
  return s!"{String.intercalate "," (closeTrace 4 pending)} | {tagResult (fileSection sections (sectionName name))} | {tagResult (fileSectionByType sections kind.toNat)}"
