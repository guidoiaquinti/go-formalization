namespace GoLean.Go.Types.PackageImports

/-- A nonnil slice view records capacity and the visible package identity tokens.
The backing store and pointer identity are checked by the native fixture. -/
structure ImportView where
  capacity : Nat
  packages : List Nat

/-- Go 1.27.0 go/types/package.go:75. The outer option denotes receiver
presence and the inner option distinguishes nil from nonnil slice headers. -/
def packageImports : Option (Option ImportView) → Except Unit (Option ImportView)
  | none => .error ()
  | some imports => .ok imports

theorem packageImports_reads (imports : Option ImportView) :
    packageImports (some imports) = .ok imports := rfl

theorem packageImports_nilReceiver : packageImports none = .error () := rfl

end GoLean.Go.Types.PackageImports
