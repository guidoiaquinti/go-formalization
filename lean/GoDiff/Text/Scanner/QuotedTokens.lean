import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.QuotedTokens

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let mode :: delimiter :: rest := row | throw (IO.userError "expected scanner quoted token")
  let s : RuneLookahead := ⟨0,rest,0,0,[]⟩
  let (result,next) : Int × RuneLookahead := match mode with
    | 0 => let next := scanEscape s delimiter; (next.cached,next)
    | 1 => let (count,next) := scanString s delimiter; (Int.ofNat count,next)
    | 2 => (0,scanRawString s)
    | 3 => (0,scanChar s)
    | _ => let next := scanComment s delimiter; (next.cached,next)
  let more := next.input.map (fun v => if v == -3 then 65533 else v)
  return s!"{result}|{String.intercalate "," (next.errorLog.map toString)}|{String.intercalate "," (more.map toString)}"
