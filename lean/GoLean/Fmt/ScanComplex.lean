import GoLean.Fmt.ConvertFloat
import GoLean.Fmt.FloatToken
import GoLean.Fmt.ScannerBase
import GoLean.Fmt.SkipSpace

namespace GoLean.Fmt

inductive ComplexScanError where
  | verb (message : List Nat)
  | eof
  | syntax
  | conversion (name : String) (status : Nat) (token : List Nat)

/-- Go 1.27.0 fmt/scan.go:810–821. String-backed scanner in newline-as-space
mode. Component conversion is left to right with half the complex bit size. -/
def ssScanComplex (parse : FloatParseBoundary) (wordSize size limit : Nat)
    (verb : Int) (input : List Nat) : Except ComplexScanError (Nat × Nat) := do
  let allowed := "beEfFgGv".toUTF8.data.toList.map UInt8.toNat
  let kind := "complex".toUTF8.data.toList.map UInt8.toNat
  let _ ← (ssOkVerb verb allowed kind).mapError .verb
  let (_, skipped, rest, stopped) := ssSkipSpace input true false false limit
  if stopped || skipped ≥ limit then throw .eof
  let (failed, real, imag, _) := ssComplexTokens rest (limit-skipped) false
  if failed then throw .syntax
  let convert := fun text =>
    (ssConvertFloat parse wordSize (size/2) text).mapError
      fun (name, status, token) => ComplexScanError.conversion name status token
  let real ← convert real
  let imag ← convert imag
  return (real, imag)

theorem ssScanComplex_limit (parse : FloatParseBoundary) (wordSize size : Nat) (input : List Nat) :
    ssScanComplex parse wordSize size 0 118 input = .error .eof := rfl

end GoLean.Fmt
