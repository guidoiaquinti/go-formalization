import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderToken

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected token fixture")
  let entry : TokenRead :=
    match fixture with
    | 0 => .token 110 ""
    | 1 => .token 102 ""
    | 2 => .token 116 ""
    | 3 => .token 34 "x"
    | 4 | 5 => .token 48 "1.25"
    | 6 => .token 48 "1e999"
    | 7 => .token 91 "["
    | 8 => .token 93 "]"
    | 9 => .truncated [44, 32]
    | 10 => .truncated [116, 114]
    | 11 => .failure "eof"
    | _ => .token 110 ""
  let cached := if fixture == 12 then some "syntax" else none
  match (decoderToken {cached, peeked := cached.isSome} entry (fixture == 5)
      (fun s => if s == "1.25" then some s else none)).2 with
  | .ok value => return value
  | .error err => return err
