import GoLean.Fmt.IntegerDispatch
import GoLean.Fmt.StringDispatch

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:502–540. The option distinguishes a nil slice
from a non-nil slice, including a non-nil empty slice. The reflective
fallback renders each byte as an unsigned integer with the same verb. -/
def ppFmtBytes (opts : TextOptions) (verb : Char) (sharp plus space sharpV : Bool)
    (data : Option (List Nat)) (typeName : String) : List Nat :=
  let bytes := data.getD []
  let typeBytes := typeName.toUTF8.data.toList.map UInt8.toNat
  let decimal := fun byte => (fmtInteger opts 3 false plus space sharp (UInt64.ofNat byte)).1
  let hex := fun byte => (ppFmt0x64 opts plus space sharp true (UInt64.ofNat byte)).1
  let bracket := fun entries : List (List Nat) => [91] ++ (entries.intersperse [32]).flatten ++ [93]
  match verb with
  | 'v' | 'd' =>
    if sharpV then
      match data with
      | none => typeBytes ++ [40,110,105,108,41]
      | some bytes => typeBytes ++ [123] ++ ((bytes.map hex).intersperse [44,32]).flatten ++ [125]
    else bracket (bytes.map decimal)
  | 's' => fmtBs opts bytes
  | 'x' => fmtBx opts sharp space false data
  | 'X' => fmtBx opts sharp space true data
  | 'q' => fmtQ opts sharp plus bytes
  | other =>
    let render := fun byte =>
      if ['b', 'o', 'O', 'c', 'U'].contains other then
        ppFmtInteger opts other false plus space sharp false (UInt64.ofNat byte)
      else
        let prefixBytes := ("%!" ++ String.singleton other ++ "(uint8=").toUTF8
        prefixBytes.data.toList.map UInt8.toNat ++ decimal byte ++ [41]
    bracket (bytes.map render)

theorem ppFmtBytes_sharp_nil (opts : TextOptions) (sharp plus space : Bool) :
    ppFmtBytes opts 'v' sharp plus space true none "[]byte" =
      [91,93,98,121,116,101,40,110,105,108,41] ∧
    ppFmtBytes opts 'v' sharp plus space true (some []) "[]byte" =
      [91,93,98,121,116,101,123,125] :=
  ⟨rfl, rfl⟩

end GoLean.Fmt
