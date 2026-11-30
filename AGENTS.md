# Working on go-formalization

Follow the contributor guide for source selection, file layout, test thresholds, registry fields and review format. [Contributor guide](CONTRIBUTING.md)

- Use Go for repository tooling, differential checks and their tests. [Coverage CLI](scripts/coverage/)
- Before editing, read the Go and Lean pins, run `make inventory TARGET=<requested-target>` (for example, `make inventory TARGET=math/bits`), and inspect the existing models and evidence. [Go version](.go-version) · [Lean toolchain](lean/lean-toolchain)
- Run `make coverage-update` and `make verify` from the repository root. Report the outcome, tested domain or case count, seeds where applicable, final inventory state and any missing verification.
- For edits limited to upstream links and finding status updates in [FINDINGS.md](FINDINGS.md), check that the upstream references match the finding and that the status follows the [finding lifecycle](FINDINGS.md#finding-lifecycle). Review the Markdown diff and skip the toolchain, inventory, coverage update and full verification steps. Run the usual checks when the change also touches a reproducer, model, differential check or coverage record.
- Leave passing evidence at `AWAITING_REVIEW` until a separate reviewer records a verdict and fingerprint. Keep repository review notes with the relevant evidence. Reserve [FINDINGS.md](FINDINGS.md) for confirmed or potential Go bugs and follow its [finding lifecycle](FINDINGS.md#finding-lifecycle) as evidence and upstream activity change.
