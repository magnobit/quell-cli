# quell-cli

The Apache-2.0 command-line wrapper for [Quell](https://github.com/magnobit/quell), a provider-neutral quantum programming language and compiler/runtime. Write a circuit once, simulate it locally, or compile it to Qiskit, OpenQASM 2, OpenQASM 3, Cirq, Braket, or Q#. Submitting to IBM Quantum, AWS Braket, Google, IonQ, Rigetti, or Azure uses your own credentials and is a separate step. QubitLabs is not required for local development. A successful compile is not a claim that a device ran.

## Install

With Go installed:

```sh
go install github.com/magnobit/quell-cli@latest
```

Or download the binary for your platform from [Releases](https://github.com/magnobit/quell-cli/releases) and put it on your `PATH`.

`github.com/magnobit/quell` and `github.com/magnobit/quell-cli` are both public on GitHub today, so `go install github.com/magnobit/quell-cli@v0.2.1` can fetch the module without a private token. The compiler's LICENSE is still proprietary and says not to disclose that source. This Apache-2.0 file covers only the wrapper in this repository. Public visibility is not an open-source grant for the compiler. See the compiler repo's `docs/QUELL_OPEN_CORE_RECOMMENDATION.md`.

## Usage

```
quell run <file.quell>                Run a circuit (local sim or a configured backend)
quell simulate <file.quell>           Local statevector run (--shots, --noise)
quell compile <file.quell>            Compile to OpenQASM, Qiskit, Cirq, Braket, or Q#
quell inspect <file.quell>            Print AST summary, canonical IR, optimized IR, or QIR subset
quell draw <file.quell>               ASCII circuit diagram
quell state <file.quell>              Exact local statevector of the gates before MEASURE
quell observe <file.quell>            Exact local expectation of an `observable`
quell gradient <file.quell>           Central-difference gradient of that expectation
quell vqe <file.quell>                Nelder-Mead minimisation of that expectation
quell assure <request.json>           Verify, lock, replay or compare programs and print the evidence as JSON
quell fmt <file.quell>                Format a Quell source file (--write to reformat in place, --check for CI)
quell lsp                             Start the language server (LSP over stdio) — diagnostics + format-on-save
quell pkg add/get/list                Manage packages (git repos, no hosted registry) — see quell pkg --help
quell serve                           Start a local HTTP compile server
quell ask "<question>"                AI assistant (needs ANTHROPIC_API_KEY)
quell convert <file.py>               Convert Python/Qiskit code to Quell
```

`draw`, `state`, `observe`, `gradient`, and `vqe` run on the local statevector only (24-qubit cap). They do not contact a provider. `gradient` is a finite difference, not the parameter-shift rule. `inspect --kind qir` is a structural export, not qir-runner execution.

### Running on real hardware

Credentials and per-backend parameters can come from `quell.config.yml`, from environment variables, or straight from the command line — a flag always wins.

```sh
quell run bell.quell --backend ibm --ibm-token $IBM_TOKEN --ibm-device ibm_brisbane

quell run bell.quell --backend azure \
  --azure-tenant-id $TID --azure-client-id $CID --azure-client-secret $SECRET \
  --azure-subscription-id $SUB --azure-resource-group $RG --azure-workspace $WS \
  --azure-target ionq.simulator
```

A parameter without a dedicated flag yet can still be sent through, without waiting on a new CLI release:

```sh
quell run bell.quell --backend ionq --ionq-api-key $KEY --set ionq.error_mitigation=true
```

Run `quell run --help` for the full per-backend flag list, or use a config file:

```yaml
# quell.config.yml
backend: ibm
ibm:
  token: ${IBM_QUANTUM_TOKEN}
  device: ibm_brisbane
```

## License

Apache 2.0 — see [LICENSE](LICENSE). This covers the CLI wrapper source in this repository. It does not relicense `github.com/magnobit/quell`. That module is public on GitHub and its LICENSE is still proprietary. The published wrapper tag today is v0.2.1. The in-tree `quell/cmd/quell` binary reports 0.0.9. Language 0.11.0 and IR `quell-ir-v1` are different numbers.
