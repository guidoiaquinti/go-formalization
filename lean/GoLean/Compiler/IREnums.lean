namespace GoLean.Compiler.IREnums

private def opNames : Array String := #[
  "XXX", "NAME", "NONAME", "TYPE", "LITERAL", "NIL", "ADD", "SUB",
  "OR", "XOR", "ADDSTR", "ADDR", "ANDAND", "APPEND", "BYTES2STR", "BYTES2STRTMP",
  "RUNES2STR", "STR2BYTES", "STR2BYTESTMP", "STR2RUNES", "SLICE2ARR", "SLICE2ARRPTR", "AS", "AS2",
  "AS2DOTTYPE", "AS2FUNC", "AS2MAPR", "AS2RECV", "ASOP", "CALL", "CALLFUNC", "CALLMETH",
  "CALLINTER", "CAP", "CLEAR", "CLOSE", "CLOSURE", "COMPLIT", "MAPLIT", "STRUCTLIT",
  "ARRAYLIT", "SLICELIT", "PTRLIT", "CONV", "CONVIFACE", "CONVNOP", "COPY", "DCL",
  "DCLFUNC", "DELETE", "DOT", "DOTPTR", "DOTMETH", "DOTINTER", "XDOT", "DOTTYPE",
  "DOTTYPE2", "EQ", "NE", "LT", "LE", "GE", "GT", "DEREF",
  "INDEX", "INDEXMAP", "KEY", "STRUCTKEY", "LEN", "MAKE", "MAKECHAN", "MAKEMAP",
  "MAKESLICE", "MAKESLICECOPY", "MUL", "DIV", "MOD", "LSH", "RSH", "AND",
  "ANDNOT", "NEW", "NOT", "BITNOT", "PLUS", "NEG", "OROR", "PANIC",
  "PRINT", "PRINTLN", "PAREN", "SEND", "SLICE", "SLICEARR", "SLICESTR", "SLICE3",
  "SLICE3ARR", "SLICEHEADER", "STRINGHEADER", "RECOVER", "RECV", "RUNESTR", "SELRECV2", "MIN",
  "MAX", "REAL", "IMAG", "COMPLEX", "UNSAFEADD", "UNSAFESLICE", "UNSAFESLICEDATA", "UNSAFESTRING",
  "UNSAFESTRINGDATA", "METHEXPR", "METHVALUE", "BLOCK", "BREAK", "CASE", "CONTINUE", "DEFER",
  "FALL", "FOR", "GOTO", "IF", "LABEL", "GO", "RANGE", "RETURN",
  "SELECT", "SWITCH", "TYPESW", "INLCALL", "MAKEFACE", "ITAB", "IDATA", "SPTR",
  "CFUNC", "CHECKNIL", "RESULT", "INLMARK", "LINKSYMOFFSET", "JUMPTABLE", "INTERFACESWITCH", "MOVE2HEAP",
  "DYNAMICDOTTYPE", "DYNAMICDOTTYPE2", "DYNAMICTYPE", "TAILCALL", "GETG", "GETCALLERSP", "END"
]

private def syntaxNames : Array String := #[
  "", "", "", "", "", "", "+", "-",
  "|", "^", "+", "&", "&&", "append", "", "",
  "", "", "", "", "", "", "=", "=",
  "", "", "", "", "", "function call", "", "",
  "", "cap", "clear", "close", "", "", "", "",
  "", "", "", "", "", "", "copy", "",
  "", "delete", "", "", "", "", "", "",
  "", "==", "!=", "<", "<=", ">=", ">", "*",
  "", "", "", "", "len", "make", "", "",
  "", "", "*", "/", "%", "<<", ">>", "&",
  "&^", "new", "!", "^", "+", "-", "||", "panic",
  "print", "println", "", "<-", "", "", "", "",
  "", "", "", "recover", "<-", "", "", "min",
  "max", "real", "imag", "complex", "unsafe.Add", "unsafe.Slice", "unsafe.SliceData", "unsafe.String",
  "unsafe.StringData", "", "", "", "break", "case", "continue", "defer",
  "fallthrough", "for", "goto", "if", "", "", "range", "return",
  "select", "switch", "", "", "", "", "", "",
  "", "", "", "inlmark"
]

private def classNames : Array String :=
  #["Pxxx", "PEXTERN", "PAUTO", "PAUTOHEAP", "PPARAM", "PPARAMOUT", "PTYPEPARAM", "PFUNC"]

def opString (op : Nat) : String := opNames[op]?.getD s!"Op({op})"

def opGoString (op : Nat) : String :=
  let spelling := syntaxNames[op]?.getD ""
  if spelling.isEmpty then opString op else spelling

def opFormat (op : Nat) (verb : Char) (plus : Bool) : String :=
  if verb == 'v' then
    if plus then opString op else opGoString op
  else s!"%!{verb}(Op={op})"

def opIsCmp (op : Nat) : Bool := [57, 58, 59, 60, 61, 62].contains op

def opIsSlice3 (op : Nat) : Option Bool :=
  if [92, 93, 94].contains op then some false
  else if [95, 96].contains op then some true
  else none

def classString (kind : Nat) : String :=
  classNames[kind]?.getD s!"Class({kind})"

set_option maxRecDepth 4096

theorem opString_invalid : opString 255 = "Op(255)" := by decide
theorem opGoString_add : opGoString 6 = "+" := by decide
theorem opFormat_debug : opFormat 6 'v' true = "ADD" := by decide
theorem opIsCmp_equality : opIsCmp 57 = true := rfl
theorem opIsSlice3_cap : opIsSlice3 96 = some true := rfl
theorem classString_invalid : classString 255 = "Class(255)" := by decide

end GoLean.Compiler.IREnums
