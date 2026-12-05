import GoLean.Text.Scanner.Pos
import GoLean.Text.Scanner.PositionString

namespace GoLean.Text.Scanner

structure DiagnosticState where
  current : PosState
  saved : CurrentPosition
  count : Int64

structure Diagnostic where
  tokenEnd : Int64
  count : Int64
  callback : Bool
  output : List UInt8

/-- Go 1.27.0 text/scanner/scanner.go:328–340. The result records state
on callback entry or the bytes written to standard error. -/
def scannerError (s : DiagnosticState) (callback : Bool) (message : List UInt8) : Diagnostic :=
  let finish := s.current.srcPos - s.current.lastCharLen
  let count := s.count + 1
  if callback then ⟨finish,count,true,message⟩
  else
    let p := if s.saved.line > 0 then s.saved else pos s.current
    let output := positionString p.filename p.line.toInt p.column.toInt ++
      [58,32] ++ message ++ [10]
    ⟨finish,count,false,output⟩

/-- Go 1.27.0 text/scanner/scanner.go:342–344. The hook models the
message returned by the delegated formatter. -/
def scannerErrorf (s : DiagnosticState) (callback : Bool) (formatted : List UInt8) : Diagnostic :=
  scannerError s callback formatted

theorem scannerError_callback (s : DiagnosticState) (message : List UInt8) :
    (scannerError s true message).count = s.count+1 ∧
    (scannerError s true message).output = message := ⟨rfl,rfl⟩

theorem scannerErrorf_forward (s : DiagnosticState) (message : List UInt8) :
    (scannerErrorf s true message).output = message := rfl

end GoLean.Text.Scanner
