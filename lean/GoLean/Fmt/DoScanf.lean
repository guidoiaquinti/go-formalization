import GoLean.Fmt.ScanAdvance
import GoLean.Fmt.ConvertString
import GoLean.Fmt.ArgumentParsing
import GoLean.Fmt.DoScan

namespace GoLean.Fmt

private def scanStringRest (input : List Nat) (verb limit : Nat) :
    Except (List Nat) (List Nat × List Nat) := do
  let value ← ssConvertString input verb limit
  let (_, skipped, rest, _) := ssSkipSpace input false false false limit
  let remaining := limit-skipped
  let unread := if verb == 113 then
      (ssQuotedString rest [] remaining).2.2.input
    else if verb == 120 || verb == 88 then
      (ssHexString ⟨rest, remaining, 0, false⟩ []).2.2.input
    else
      (ssToken rest [] remaining true false false false (fun r => scanNotSpace r)).2.2.2.1
  return (value, unread)

private def scanErrorText (bytes : List Nat) : String :=
  String.fromUTF8! ⟨(bytes.map UInt8.ofNat).toArray⟩

/-- Go 1.27.0 fmt/scan.go:1181–1234. Input is a string-backed reader
and operands are string or byte-slice destinations. -/
def ssDoScanf (format input : List Nat) (operands : Nat) : ScanWords :=
  let rec loop (format input : List Nat) (eof : Bool)
      (remaining : Nat) (values : List (List Nat)) : Nat → ScanWords
    | 0 => (values.reverse, none)
    | fuel+1 =>
      if format.isEmpty then
        (values.reverse, if remaining == 0 then none else some "too many operands")
      else
        match ssAdvance ⟨input, 0, input.length+1, eof⟩ format with
        | .error (message, _) => (values.reverse, some message)
        | .ok (offset, advanced) =>
          if offset > 0 then
            loop (format.drop offset.toNat) advanced.input advanced.eof remaining values fuel
          else if format.head? != some 37 then
            (values.reverse, if offset < 0 then some "input does not match format"
              else if remaining > 0 then some "too many operands" else none)
          else
            let (width, present, index) := parseNum format 1 (format.length-1)
            let (verb, verbWidth) := GoLean.Unicode.Utf8.decodeRuneInString (format.drop index)
            let restFormat := format.drop (index+verbWidth)
            let (failed, _, restInput, stopped) :=
              if verb == 99 then (false, 0, advanced.input, advanced.eof)
              else ssSkipSpace advanced.input false false advanced.eof (advanced.input.length+1)
            if failed then (values.reverse, some "unexpected newline")
            else if verb == 37 then
              let (tag, _, unread, stopped) :=
                ssScanPercent restInput false false stopped (restInput.length+1)
              if tag == 0 then loop restFormat unread stopped remaining values fuel
              else (values.reverse, some (if tag == 1 then "EOF" else "missing literal %"))
            else if remaining == 0 then
              (values.reverse, some ("too few operands for format '%" ++
                scanErrorText (format.drop index) ++ "'"))
            else
              let limit := if present then width else restInput.length+1
              match scanStringRest restInput verb limit with
              | .error message => (values.reverse, some (scanErrorText message))
              | .ok (value, unread) => loop restFormat unread false (remaining-1) (value :: values) fuel
  loop format input false operands [] (format.length+1)

/-- Go 1.27.0 fmt/scan.go:141–147. -/
def fscanf (format input : List Nat) (operands : Nat) : ScanWords := ssDoScanf format input operands

/-- Go 1.27.0 fmt/scan.go:113–115 and 80–82. String and stdin supply the input bytes. -/
def sscanf (format input : List Nat) (operands : Nat) : ScanWords := fscanf format input operands
def scanfStdin (format input : List Nat) (operands : Nat) : ScanWords := fscanf format input operands

theorem ssDoScanf_empty (input : List Nat) : ssDoScanf [] input 0 = ([], none) := rfl
theorem fscanf_empty (input : List Nat) : fscanf [] input 0 = ([], none) := rfl
theorem sscanf_empty (input : List Nat) : sscanf [] input 0 = ([], none) := rfl
theorem scanfStdin_empty (input : List Nat) : scanfStdin [] input 0 = ([], none) := rfl

end GoLean.Fmt
