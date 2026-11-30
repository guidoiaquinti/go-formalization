namespace GoLean.Encoding.Json.ErrorClasses

inductive ErrorKind where
  | nilError | directEOF | unexpectedEOF | wrappedEOF
  | semantic | syntactic | typedNilSemantic | typedNilSyntactic | ioError
  | wrappedSemantic | wrappedSyntactic | wrappedIO
  | unsupported | wrappedUnsupported | ordinary
deriving DecidableEq

def isSemanticError (kind : ErrorKind) : Bool := kind == .semantic || kind == .typedNilSemantic

def isSyntacticError (kind : ErrorKind) : Bool := kind == .syntactic || kind == .typedNilSyntactic

def isFatalError (kind : ErrorKind) (legacy : Bool) : Bool :=
  !legacy || isSyntacticError kind || kind == .ioError

def toUnexpectedEOF (kind : ErrorKind) : ErrorKind :=
  if kind == .directEOF then .unexpectedEOF else kind

inductive UnsupportedRewrite where
  | keep
  | replace (message : List Nat)
  | nilPointer

def wrapErrUnsupported (kind : ErrorKind) (what : List Nat) : UnsupportedRewrite :=
  if kind == .unsupported || kind == .wrappedUnsupported then
    .replace (what ++ (" may not return errors.ErrUnsupported".toUTF8.data.toList.map UInt8.toNat))
  else if kind == .typedNilSemantic || kind == .typedNilSyntactic then .nilPointer
  else .keep

theorem isSemanticError_wrapped : isSemanticError .wrappedSemantic = false := rfl
theorem isSyntacticError_wrapped : isSyntacticError .wrappedSyntactic = false := rfl
theorem isFatalError_legacyIo : isFatalError .ioError true = true := rfl
theorem toUnexpectedEOF_wrapped : toUnexpectedEOF .wrappedEOF = .wrappedEOF := rfl
theorem wrapErrUnsupported_plainEOF (what : List Nat) : wrapErrUnsupported .directEOF what = .keep := rfl

end GoLean.Encoding.Json.ErrorClasses
