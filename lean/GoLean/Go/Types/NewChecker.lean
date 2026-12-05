namespace GoLean.Go.Types.NewChecker

structure Config where
  context : Option Nat

structure Checker where
  allocatedConfig : Bool
  context : Option Nat
  fileSet : Option Nat
  pkg : Option Nat
  allocatedInfo : Bool
  objMap : Option (List Nat)
  impMap : Option (List Nat)
  usedVars : Option (List Nat)
  usedPkgNames : Option (List Nat)

/-- Go 1.27.0 src/go/types/check.go:236–264. The optional inputs model
pointer presence, with supplied non-nil identities carried through unchanged.
A present list represents an allocated map. -/
def newChecker (conf : Option Config) (fileSet pkg info : Option Nat) : Checker :=
  let config := conf.getD ⟨none⟩
  ⟨conf.isNone, config.context, fileSet, pkg, info.isNone, some [], some [], some [], some []⟩

theorem newChecker_defaults (fileSet pkg : Option Nat) :
    (newChecker none fileSet pkg none).allocatedConfig = true ∧
      (newChecker none fileSet pkg none).context = none ∧
      (newChecker none fileSet pkg none).allocatedInfo = true :=
  ⟨rfl, rfl, rfl⟩

theorem newChecker_inputs (conf : Config) (fileSet pkg : Option Nat) (info : Nat) :
    (newChecker (some conf) fileSet pkg (some info)).context = conf.context ∧
      (newChecker (some conf) fileSet pkg (some info)).fileSet = fileSet ∧
      (newChecker (some conf) fileSet pkg (some info)).pkg = pkg :=
  ⟨rfl, rfl, rfl⟩

end GoLean.Go.Types.NewChecker
