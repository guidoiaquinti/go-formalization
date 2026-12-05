import GoLean.Fmt.TextPadding

namespace GoLean.Fmt

private def radixDigits (base value : Nat) (upper : Bool) (out : List Nat) : Nat → List Nat
  | 0 => out
  | fuel+1 =>
    let nibble := value % base
    let digit := if nibble < 10 then 48+nibble else (if upper then 55 else 87)+nibble
    let out := digit :: out
    if value < base then out else radixDigits base (value / base) upper out fuel

/-- Go 1.27.0 fmt/format.go:197–325. The verb index selects b, o, O, d, x,
or X. Width and precision come from parsed options, with absent fields zero. -/
def fmtInteger (opts : TextOptions) (verb : Nat) (signed plus space sharp : Bool)
    (value : UInt64) : List Nat × Bool :=
  let negative := signed && value.toNat ≥ 2^63
  let magnitude := if negative then 2^64-value.toNat else value.toNat
  let width := opts.width.getD 0
  let spaceOpts := { opts with zero := false }
  if opts.precision == some 0 && magnitude == 0 then
    ((writePadding spaceOpts [] 0 width).1, opts.zero)
  else
    let base := if verb == 0 then 2 else if verb ≤ 2 then 8 else if verb == 3 then 10 else 16
    let sign := if negative then [45] else if plus then [43] else if space then [32] else []
    let precision := opts.precision.getD (if opts.zero && !opts.left then width - (sign.length : Int) else 0)
    let num := radixDigits base magnitude (verb == 5) [] 64
    let num := List.replicate (precision.toNat - num.length) 48 ++ num
    let marker := if !sharp then [] else if base == 2 then [48, 98]
      else if base == 8 && num.head? != some 48 then [48]
      else if base == 16 then [48, if verb == 5 then 88 else 120] else []
    let octal := if verb == 2 then [48,111] else []
    (pad spaceOpts (sign ++ octal ++ marker ++ num), opts.zero)

theorem fmtInteger_zero_precision (opts : TextOptions) (verb : Nat)
    (signed plus space sharp : Bool) :
    (fmtInteger { opts with precision := some 0 } verb signed plus space sharp 0).1 =
      (writePadding { opts with zero := false } [] 0 (opts.width.getD 0)).1 := by
  cases signed <;> rfl

/-- Go 1.27.0 fmt/print.go:406–411. The temporary sharp flag selects the
hexadecimal prefix. The result carries the restored sharp and zero flags. -/
def ppFmt0x64 (opts : TextOptions) (plus space originalSharp leading0x : Bool)
    (value : UInt64) : List Nat × Bool × Bool :=
  let (bytes, zero) := fmtInteger opts 4 false plus space leading0x value
  (bytes, originalSharp, zero)

theorem ppFmt0x64_restores_sharp (opts : TextOptions) (plus space saved leading0x : Bool)
    (value : UInt64) :
    (ppFmt0x64 opts plus space saved leading0x value).2.1 = saved ∧
    (ppFmt0x64 opts plus space saved leading0x value).1 =
      (ppFmt0x64 opts plus space (!saved) leading0x value).1 := by
  constructor <;> rfl

end GoLean.Fmt
