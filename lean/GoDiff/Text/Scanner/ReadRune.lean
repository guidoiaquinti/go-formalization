import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.ReadRune

open GoLean.Text.Scanner

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!,digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let steps :: chunk :: fail :: token :: bytes := row
    | throw (IO.userError "expected scanner rune source")
  let s : RuneReader := ⟨[],0,0,bytes.map Int.toNat,chunk.toNat,fail == 1,token,0,[],1,0,0,0,[]⟩
  let (out,next) := (List.range steps.toNat).foldl (fun (out,s) _ =>
    let (r,next) := scannerNext s
    let fields := [r,next.cursor,next.offset,next.line,next.column,next.previousLine,next.width,
                   next.tokenPosition,next.tokenEnd,next.buffer.length]
    (String.intercalate "," (fields.map toString)::out,next)) ([],s)
  return String.intercalate "|" (out.reverse ++ [hex next.tokenBuffer,
    String.intercalate "," (next.errors.map toString),hex next.buffer,hex next.remainder])
