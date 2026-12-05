namespace GoLean.Text.Scanner

/-- State projections for Go 1.27.0 text/scanner/scanner.go:181–211.
Reader and callback identities are abstract tokens. The source buffer tail
and saved token bytes represent contents, without allocation identity. -/
structure InitState where
  source : Int
  head : Nat
  tail : List Nat
  sourcePos : Int
  sourceEnd : Int
  sourceOffset : Int
  line : Int
  column : Int
  lastLineLen : Int
  lastCharLen : Int
  tokenBuffer : List Nat
  tokenStart : Int
  tokenEnd : Int
  lookahead : Int
  errorHandler : Bool
  errorCount : Int
  mode : Nat
  whitespace : Nat
  identPredicate : Bool
  filename : List Nat
  tokenOffset : Int
  tokenLine : Int
  tokenColumn : Int

def scannerInit (s : InitState) (source : Int) : InitState :=
  { s with
    source := source
    head := 128
    sourcePos := 0
    sourceEnd := 0
    sourceOffset := 0
    line := 1
    column := 0
    lastLineLen := 0
    lastCharLen := 0
    tokenStart := -1
    lookahead := -2
    errorHandler := false
    errorCount := 0
    mode := 1012
    whitespace := 4294977024
    tokenLine := 0 }

theorem scannerInit_retainsCallbacksAndFilename (s : InitState) (source : Int) :
    (scannerInit s source).identPredicate = s.identPredicate ∧
    (scannerInit s source).filename = s.filename ∧
    (scannerInit s source).errorHandler = false := ⟨rfl,rfl,rfl⟩

end GoLean.Text.Scanner
