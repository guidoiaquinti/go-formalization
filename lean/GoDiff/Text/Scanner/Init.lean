import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Init

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let [seed,pos,end_,offset,line,col,lastLine,lastChar,tokPos,tokEnd,ch,err,count,mode,white,
       ident,pOffset,pLine,pCol,source] := row
    | throw (IO.userError "expected Scanner.Init state")
  let sample := fun i : Nat => (seed.toNat + 17*i) % 256
  let filename := [sample 3,sample 4]
  let token := [sample 17,sample 18,sample 19]
  let tail := [sample 23,sample 24]
  let s : InitState :=
    ⟨0,sample 0,tail,pos,end_,offset,line,col,lastLine,lastChar,token,tokPos,tokEnd,ch,err == 1,count,
      mode.toNat,white.toNat,ident == 1,filename,pOffset,pLine,pCol⟩
  let next := scannerInit s source
  return String.intercalate " " <|
    [next.source, next.head, next.sourcePos,next.sourceEnd,next.sourceOffset,next.line,next.column,
     next.lastLineLen,next.lastCharLen,next.tokenStart,next.tokenEnd,next.lookahead,
     next.errorHandler.toNat,next.errorCount,next.mode,next.whitespace,next.identPredicate.toNat,
     next.tokenOffset,next.tokenLine,next.tokenColumn].map toString ++
    (next.filename ++ next.tokenBuffer ++ next.tail).map toString
