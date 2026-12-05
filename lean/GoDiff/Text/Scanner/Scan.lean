import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Scan
import GoLean.Unicode.Utf8.DecodeRune

open GoLean.Text.Scanner

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!,digits[byte%16]!])

private structure Event where
  offset : Nat
  line : Nat
  column : Nat
  rune : Int
  deriving Inhabited

private def events (bytes : List Nat) (offset line column : Nat) : Nat → List Event
  | 0 => []
  | fuel+1 =>
    if bytes.isEmpty then [⟨offset,line,column,-1⟩]
    else
      let (ch,width) := GoLean.Unicode.Utf8.decodeRune bytes
      let out := ⟨offset,line,column,if ch == 65533 && width == 1 then -3 else Int.ofNat ch⟩
      out :: events (bytes.drop width) (offset+width)
        (if ch == 10 then line+1 else line) (if ch == 10 then 1 else column+1) fuel

private def eventIndex (n : Nat) (s : RuneLookahead) : Nat :=
  n - s.input.length - (if s.cached == -1 then 0 else 1)

private def trace (opts : ScanOptions) (positions : Array Event) (n : Nat) (bytes : List Nat)
    (s : RuneLookahead) : Nat → List String
  | 0 => []
  | fuel+1 =>
    let (tok,start,next) := scan s opts
    let startEvent := positions[eventIndex n start]!
    let stopEvent := positions[eventIndex n next]!
    let token := hex ((bytes.drop startEvent.offset).take (stopEvent.offset-startEvent.offset))
    let l := if n == 0 then 0 else startEvent.line
    let c := if n == 0 then 0 else startEvent.column
    let row := s!"{tok}:{startEvent.offset}:{l}:{c}:{token}:{String.intercalate "," (next.errorLog.map toString)}"
    row :: if tok == -1 then [] else trace opts positions n bytes next fuel

def main : IO Unit := runTuple fun row => do
  let mode :: whitespace :: custom :: rest := row | throw (IO.userError "expected scanner stream")
  let bytes := rest.map Int.toNat
  let positions := (events bytes 0 1 1 (bytes.length+1)).toArray
  let runes := (positions.extract 0 (positions.size-1)).toList.map Event.rune
  let predicate : Option (Int → Int → Bool) :=
    if custom == 0 then none
    else some (fun r i => r == 45 || (i > 0 && r == 95) || GoLean.Unicode.Classification.isLetter r)
  let opts : ScanOptions := ⟨mode.toNat,whitespace.toNat,predicate⟩
  let result := trace opts positions runes.length bytes ⟨-2,runes,0,0,[]⟩ (runes.length+1)
  return String.intercalate "|" result
