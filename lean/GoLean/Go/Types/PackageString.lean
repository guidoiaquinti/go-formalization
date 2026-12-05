import GoLean.Strconv.QuoteString

namespace GoLean.Go.Types.PackageString

abbrev Bytes := List Nat

structure Package where
  name : Bytes
  path : Bytes

/-- Go 1.27.0, go/types/package.go:81–83.
The raw name is followed by the Go-quoted path. A nil package panics. -/
def packageString : Option Package → Except Unit Bytes
  | none => .error ()
  | some pkg =>
    .ok ([112, 97, 99, 107, 97, 103, 101, 32] ++ pkg.name ++ [32, 40] ++
      GoLean.Strconv.QuoteString.quote pkg.path ++ [41])

theorem nilReceiver : packageString none = .error () := rfl

theorem byteFraming (name path : Bytes) :
    packageString (some ⟨name, path⟩) =
      .ok ([112, 97, 99, 107, 97, 103, 101, 32] ++ name ++ [32, 40] ++
        GoLean.Strconv.QuoteString.quote path ++ [41]) := rfl

theorem zeroValue :
    packageString (some ⟨[], []⟩) =
      .ok [112, 97, 99, 107, 97, 103, 101, 32, 32, 40, 34, 34, 41] := rfl

end GoLean.Go.Types.PackageString
