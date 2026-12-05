import GoLean.Fmt.ArgumentParsing
import GoLean.Fmt.IntegerDispatch
import GoLean.Fmt.StringDispatch
import GoLean.Fmt.ArgumentDiagnostics
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Fmt

inductive PrintOperand where
  | integer (value : Int)
  | string (value : List Nat)

private def printBytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def operandType : PrintOperand → String
  | .integer _ => "int"
  | .string _ => "string"

private def printOperand (operand : PrintOperand) (verb : Char) (opts : TextOptions)
    (plus space sharp sharpV : Bool) : List Nat :=
  if verb == 'T' then fmtS opts (printBytes (operandType operand))
  else
    let invalid := fun text => (ppBadVerb [] verb.toNat (some (operandType operand, text)) none).1
    match operand with
    | .integer n =>
      let word := UInt64.ofNat (n % (2^64)).toNat
      if "vdboxXOcqU".contains verb then ppFmtInteger opts verb true plus space sharp sharpV word
      else invalid (ppFmtInteger opts 'v' true plus space sharp sharpV word)
    | .string text =>
      if verb == 'w' || verb == 'p' then invalid (fmtS opts text)
      else ppFmtString opts verb sharp plus space sharpV text

private structure Directive where
  index : Nat := 0
  arg : Nat := 0
  afterIndex : Bool := false
  reordered : Bool := false
  good : Bool := true
  plus : Bool := false
  space : Bool := false
  sharp : Bool := false
  opts : TextOptions := ⟨none, none, false, false⟩
  diagnostic : List Nat := []

private def takePrintFlags (data : List Nat) (d : Directive) : Nat → Directive
  | 0 => d
  | fuel+1 =>
    let next := { d with index := d.index+1 }
    match data[d.index]? with
    | some 35 => takePrintFlags data { next with sharp := true } fuel
    | some 48 => takePrintFlags data { next with opts := { d.opts with zero := true } } fuel
    | some 43 => takePrintFlags data { next with plus := true } fuel
    | some 45 => takePrintFlags data { next with opts := { d.opts with left := true } } fuel
    | some 32 => takePrintFlags data { next with space := true } fuel
    | _ => d

private def takePrintIndex (data : List Nat) (count : Nat) (d : Directive) : Directive :=
  let (arg, index, after, reordered, good) :=
    argNumber data d.arg d.index count d.reordered d.good
  { d with arg := arg, index := index, afterIndex := after, reordered := reordered, good := good }

private def takePrintWidth (data : List Nat) (args : List IntegerArgument) (d : Directive) : Directive :=
  if data[d.index]? == some 42 then
    let (width, ok, arg) := intFromArg args d.arg
    let opts := { d.opts with
      width := if ok then some width.natAbs else none
      left := d.opts.left || width < 0
      zero := d.opts.zero && width ≥ 0 }
    { d with
      index := d.index+1
      arg := arg
      afterIndex := false
      opts := opts
      diagnostic := if ok then [] else printBytes "%!(BADWIDTH)" }
  else
    let (width, ok, index) := parseNum data d.index data.length
    { d with
      index := index
      good := d.good && !(d.afterIndex && ok)
      opts := { d.opts with width := if ok then some width else none } }

private def takePrintPrecision (data : List Nat) (args : List IntegerArgument) (d : Directive) :
    Directive :=
  if d.index+1 < data.length && data[d.index]? == some 46 then
    let d := takePrintIndex data args.length { d with index := d.index+1, good := d.good && !d.afterIndex }
    if data[d.index]? == some 42 then
      let (precision, ok, arg) := intFromArg args d.arg
      let ok := ok && precision ≥ 0
      { d with
        index := d.index+1
        arg := arg
        afterIndex := false
        diagnostic := d.diagnostic ++ (if ok then [] else printBytes "%!(BADPREC)")
        opts := { d.opts with precision := if ok then some precision else none } }
    else
      let (precision, ok, index) := parseNum data d.index data.length
      { d with index := index, opts := { d.opts with precision := some (if ok then precision else 0) } }
  else d

private def finishPrintf (args : List PrintOperand) (next : Nat) (reordered : Bool) : List Nat :=
  if reordered || next ≥ args.length then []
  else
    let parts := (args.drop next).map fun arg =>
      printBytes (operandType arg ++ "=") ++
        printOperand arg 'v' ⟨none,none,false,false⟩ false false false false
    printBytes "%!(EXTRA " ++ (parts.intersperse [44,32]).flatten ++ [41]

/-- Go 1.27.0 fmt/print.go:1007–1183. Supports the sampled int and string
operands and models wrapped argument indices independently of rendering. -/
def ppDoPrintf (format : List Nat) (args : List PrintOperand) :
    List Nat × List Nat × Bool :=
  let ints := args.map fun arg => match arg with
    | .integer n => IntegerArgument.signed n
    | .string _ => .other
  let rec loop (rest : List Nat) (arg : Nat) (reordered : Bool) (wraps : List Nat) :
      Nat → List Nat × List Nat × Bool
    | 0 => (finishPrintf args arg reordered, wraps, reordered)
    | fuel+1 =>
      let literal := rest.takeWhile (· != 37)
      let after := rest.drop literal.length
      if after.isEmpty then (literal ++ finishPrintf args arg reordered, wraps, reordered)
      else
        let data := after.drop 1
        let d := takePrintFlags data { arg := arg, reordered := reordered } data.length
        let d := takePrintIndex data args.length d
        let d := takePrintWidth data ints d
        let d := takePrintPrecision data ints d
        let d := if d.afterIndex then d else takePrintIndex data args.length d
        if d.index ≥ data.length then
          (literal ++ d.diagnostic ++ printBytes "%!(NOVERB)" ++ finishPrintf args d.arg d.reordered,
            wraps, d.reordered)
        else
          let (rune, width) := GoLean.Unicode.Utf8.decodeRune (data.drop d.index)
          let verb := Char.ofNat rune
          let (next, emitted, wraps) :=
            if verb == '%' then (d.arg, [37], wraps)
            else if !d.good then (d.arg, ppBadArgNum [] rune, wraps)
            else match args[d.arg]? with
              | none => (d.arg, ppMissingArg [] rune, wraps)
              | some operand =>
                let normalized := verb == 'v' || verb == 'w'
                let rendered := printOperand operand verb d.opts
                  (d.plus && !normalized) d.space (d.sharp && !normalized) (d.sharp && normalized)
                (d.arg+1, rendered, if verb == 'w' then wraps ++ [d.arg] else wraps)
          let (tail, wraps, reordered) := loop (data.drop (d.index+width)) next d.reordered wraps fuel
          (literal ++ d.diagnostic ++ emitted ++ tail, wraps, reordered)
  loop format 0 false [] (format.length+1)

theorem ppDoPrintf_empty : ppDoPrintf [] [] = ([], [], false) := rfl

/-- Go 1.27.0 fmt/print.go:229–235. -/
def sprintf (format : List Nat) (args : List PrintOperand) : List Nat :=
  (ppDoPrintf format args).1

/-- Go 1.27.0 fmt/print.go:239–245. -/
def appendf (dst format : List Nat) (args : List PrintOperand) : List Nat :=
  dst ++ sprintf format args

/-- Go 1.27.0 fmt/print.go:214–220. The integer error label identifies the writer's result. -/
def fprintf (write : List Nat → Nat × Nat) (format : List Nat) (args : List PrintOperand) :
    List Nat × Nat × Nat :=
  let bytes := sprintf format args
  (bytes, write bytes)

/-- Go 1.27.0 fmt/print.go:224–226. -/
def printfStdout (stdout : List Nat → Nat × Nat) (format : List Nat) (args : List PrintOperand) :
    List Nat × Nat × Nat :=
  fprintf stdout format args

theorem sprintf_empty : sprintf [] [] = [] := rfl

theorem appendf_prefix (dst format : List Nat) (args : List PrintOperand) :
    (appendf dst format args).take dst.length = dst := by simp [appendf]

theorem fprintf_writer_result (write : List Nat → Nat × Nat) (format : List Nat)
    (args : List PrintOperand) :
    (fprintf write format args).2 = write (sprintf format args) := rfl

theorem printfStdout_result (stdout : List Nat → Nat × Nat) (format : List Nat)
    (args : List PrintOperand) :
    (printfStdout stdout format args).2 = stdout (sprintf format args) := rfl

end GoLean.Fmt
