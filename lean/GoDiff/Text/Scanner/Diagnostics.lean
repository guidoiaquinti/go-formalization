import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Diagnostics

open GoLean.Text.Scanner

private def hex (data : List UInt8) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte.toNat/16]!,digits[byte.toNat%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode,callback,srcPos,width,line,col,previous,savedLine,savedCol,count,seed,size] := row
    | throw (IO.userError "expected scanner diagnostic inputs")
  let message := (List.range size.toNat).map fun i => (seed.toNat+17*i).toUInt8
  let filename : List UInt8 := if seed % 3 != 0 then [115,128] else if seed % 2 != 0 then [255,99] else []
  let current : PosState := ⟨filename,0,srcPos.toInt64,
                             width.toInt64,line.toInt64,col.toInt64,previous.toInt64⟩
  let saved : CurrentPosition := ⟨filename,0,savedLine.toInt64,savedCol.toInt64⟩
  let s : DiagnosticState := ⟨current,saved,count.toInt64⟩
  let out := if mode == 0 then scannerError s (callback == 1) message
             else scannerErrorf s (callback == 1)
               (s!"number={line}, text=".toUTF8.data.toList ++ message)
  return s!"{out.tokenEnd.toInt}|{out.count.toInt}|{out.callback}|{hex out.output}"
