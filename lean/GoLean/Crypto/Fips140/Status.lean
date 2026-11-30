namespace GoLean.Crypto.Fips140.Status

structure Mode where
  enabled : Bool
  debug : Bool
  strict : Bool
  deriving DecidableEq

def mode : String → Except String Mode
  | "" | "off" => .ok ⟨false, false, false⟩
  | "on" => .ok ⟨true, false, false⟩
  | "only" => .ok ⟨true, false, true⟩
  | "debug" => .ok ⟨true, true, false⟩
  | bad => .error ("fips140: unknown GODEBUG setting fips140=" ++ bad)

def enabled (state : Mode) (verified : Bool) : Except String Bool :=
  if state.enabled && !verified then
    .error "crypto/fips140: FIPS 140-3 mode enabled, but integrity check didn't pass"
  else .ok state.enabled

def enforced (state : Mode) (bypassed : Bool) : Bool := state.strict && !bypassed

def onlyEnforced (state : Mode) (bypassed : Bool) : Bool := enforced state bypassed

def moduleName : String := "Go Cryptographic Module"

def internalVersion (frozen : Option String) : String := frozen.getD "latest"

def version (frozen : Option String) : String := internalVersion frozen

def approvedHash (digestType : Nat) : Bool := digestType < 3

def isDefaultReader (carriesMarker : Bool) : Bool := carriesMarker

def approvedRandomReader (carriesMarker : Bool) : Bool := isDefaultReader carriesMarker

def supported (os arch : String) (pureGo asan boring : Bool) : Option String :=
  if pureGo then some "FIPS 140-3 mode is incompatible with the purego build tag"
  else if asan then some "FIPS 140-3 mode is incompatible with ASAN"
  else if arch == "wasm" || (os == "windows" && arch == "386") || os == "openbsd" || os == "aix" then
    some ("FIPS 140-3 mode is not supported on " ++ os ++ "-" ++ arch)
  else if boring then some "FIPS 140-3 mode is incompatible with GOEXPERIMENT=boringcrypto"
  else none

theorem mode_only : mode "only" = .ok ⟨true, false, true⟩ := rfl

theorem enabled_unverified :
    enabled ⟨true, false, false⟩ false =
      .error "crypto/fips140: FIPS 140-3 mode enabled, but integrity check didn't pass" := rfl

theorem enforced_off (flag : Bool) : enforced ⟨false,false,false⟩ flag = false := rfl

theorem onlyEnforced_off (flag : Bool) : onlyEnforced ⟨false,false,false⟩ flag = false := rfl

theorem moduleName_text : moduleName = "Go Cryptographic Module" := rfl

theorem internalVersion_latest : internalVersion none = "latest" := rfl

theorem version_latest : version none = "latest" := rfl

theorem approvedHash_sha3 : approvedHash 2 = true := rfl

theorem isDefaultReader_marker : isDefaultReader true = true := rfl

theorem approvedRandomReader_marker : approvedRandomReader true = true := rfl

theorem supported_pureGo (os arch : String) (asan boring : Bool) :
    supported os arch true asan boring = some "FIPS 140-3 mode is incompatible with the purego build tag" := rfl

end GoLean.Crypto.Fips140.Status
