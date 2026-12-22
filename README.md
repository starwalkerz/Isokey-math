# Isokey Math

**An executable mathematical foundation for Isokey: Bruhat–Tits geometry, Ramanujan graphs, quaternionic arithmetic, Cayley Torus key rings, and isogeny-based capability systems.**

[![Language](https://img.shields.io/badge/language-Go-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Dependencies](https://img.shields.io/badge/dependencies-standard%20library-brightgreen.svg)](#design-principles)
[![Status](https://img.shields.io/badge/status-research%20and%20development-orange.svg)](#implementation-status)

---

DEVELOPER NOTE: https://github.com/starwalkerz/Isokey-math/blob/main/internal/algebra/field_no_divide_by_zero.go REPLACES THE ORIGINAL FILE field.go as an update that solves the edge case of " var f algebra.Field = 0 " thereby dividing by zero. Use that for production, maybe? legacy file is provided for reference. Pick one. Remove the file you don't want to use. The same update has been applied to order.go by implementing the fix in order_no_divide_by_zero.go

UPDATE: Just use field_no_divide_by_zero.go and ideal_new.go and order_new.go they're good enough. Remember that this repo is for testing only! not production-ready!

## 1. Purpose

`isokey-math` is a standalone mathematical and computational library for developing and verifying the mathematical structures underlying Isokey.

The project investigates how hierarchical cryptographic authority can be constructed from arithmetic groups, geometric actions, expander graphs, quaternionic structures, and isogeny-based mathematics.

Its central architectural proposition is:

**Isokey is a minimal, isogeny-based hierarchical capability system in which an administrator derives and delegates cryptographic authority through a Cayley Torus Key Ring, while epoch rotation and signed revocation records govern which issued capabilities remain valid.**

This repository develops the mathematical substrate independently of the eventual capability kernel.

It is not the kernel itself, a cryptographic protocol implementation, or a finished post-quantum security system.

The objective is to establish mathematical correctness before introducing implementation-specific security mechanisms.

## 2. Mathematical architecture

The project follows a layered construction.

```text
                    ISOKEY MATH
                         |
                         |
              BRUHAT–TITS GEOMETRY
                         |
               Local p-adic arithmetic
                         |
                Quaternionic action
                         |
                         v
                  RAMANUJAN / LPS
                         |
                Arithmetic quotients
                         |
                 Finite Cayley graphs
                         |
                         v
                 CAYLEY TORUS
                         |
               Hierarchical key rings
                         |
                         v
                ISOGENY MATHEMATICS
                         |
                 Arithmetic actions
                         |
                         v
                 HASH-TO-WALK
                         |
                 Deterministic walks
                         |
                         v
               CAPABILITY KERNEL
                         |
               Derivation / delegation
               Epoch rotation
               Signed revocation
```

The layers are deliberately separated.

The mathematical objects must remain independently understandable, testable, and replaceable without requiring the capability kernel to depend on a particular implementation of their underlying arithmetic.

### 2.1 Bruhat–Tits geometry

The foundational geometric structure is the Bruhat–Tits tree associated with:

\[
PGL_2(\mathbb Q_p).
\]

Its vertices are homothety classes of rank-two lattices:

\[
[\Lambda], \qquad
\Lambda \subset \mathbb Q_p^2.
\]

Two lattices are equivalent when:

\[
\Lambda' = a\Lambda,
\qquad a\in\mathbb Q_p^\times.
\]

For a prime \(p\), the tree is \((p+1)\)-regular.

The tree provides the local geometric structure on which subsequent arithmetic constructions operate.

The implementation must preserve the distinction between:

- Exact mathematical lattices.
- Finite-precision \(p\)-adic representations.
- Homothety classes.
- Actual tree vertices.
- Finite computational approximations.

Finite precision must never be confused with exact arithmetic in \(\mathbb Q_p\).

### 2.2 Hamilton quaternion algebra

The initial arithmetic construction uses the Hamilton quaternion algebra:

\[
B=(-1,-1)_{\mathbb Q}.
\]

For:

\[
q=a+bi+cj+dk,
\]

the quaternion norm is:

\[
N(q)=a^2+b^2+c^2+d^2.
\]

The algebra splits at odd primes:

\[
B\otimes_{\mathbb Q}\mathbb Q_p
\cong M_2(\mathbb Q_p).
\]

For primes satisfying:

\[
p\equiv1\pmod4,
\]

we can choose:

\[
\epsilon^2=-1
\]

in \(\mathbb Q_p\).

This gives the local matrix representation:

\[
\rho_p(q)=
\begin{pmatrix}
a+b\epsilon & c+d\epsilon\\
-c+d\epsilon & a-b\epsilon
\end{pmatrix}.
\]

An essential invariant is:

\[
\det(\rho_p(q))=N(q).
\]

The local embedding must preserve both multiplication and norm.

### 2.3 Ramanujan graphs and LPS

The first reference arithmetic construction is the Lubotzky–Phillips–Sarnak (LPS) construction.

The implementation uses two distinct primes:

\[
p\equiv1\pmod4,
\qquad
q\equiv1\pmod4,
\qquad
p\ne q.
\]

The quaternionic generators have norm:

\[
N(g_i)=p.
\]

The canonical generator set contains:

\[
|\mathcal S|=p+1.
\]

Reduction modulo \(q\) produces finite-field matrix representations.

The expected projective group depends on the Legendre symbol:

\[
\left(\frac pq\right)=
\begin{cases}
+1 & PSL_2(\mathbb F_q),\\
-1 & PGL_2(\mathbb F_q).
\end{cases}
\]

The finite Cayley graph is constructed using the projective reductions of the quaternionic generators.

The implementation must distinguish:

- Generator construction.
- Finite-group enumeration.
- Projective equivalence.
- Cayley graph construction.
- Connectivity.
- Bipartiteness.
- Spectral verification.
- Ramanujan bounds.

These are separate mathematical properties.

A connected regular Cayley graph is not automatically a proven Ramanujan graph. Numerical spectral calculations are useful for experiments but do not replace the relevant mathematical theorem and its hypotheses.

### 2.4 Cayley Torus Key Ring

The Cayley Torus Key Ring is the proposed hierarchical authority structure.

Its purpose is to provide an arithmetic framework for deriving and delegating capabilities.

The construction must establish:

- Canonical key-ring elements.
- Group or semigroup operations, as appropriate to the final construction.
- Deterministic derivation.
- Hierarchical relationships.
- Delegation constraints.
- Epoch-dependent validity.
- Revocation compatibility.

The Cayley Torus must be developed as an independent mathematical layer rather than being treated as an ordinary Cayley graph with a different name.

Its precise algebraic structure, construction and security properties remain subjects of implementation and verification.

### 2.5 Isogeny mathematics

Isogeny-based mathematics is the proposed cryptographic foundation of the eventual capability system.

The mathematical layer must establish the relevant objects, maps, composition rules, equivalence relations and computational assumptions before these are used by the kernel.

The architecture deliberately separates the mathematical construction from any particular cryptographic implementation.

No claim of quantum resistance follows merely from using isogenies or an acyclic architecture.

Post-quantum security must be established through an appropriate, independently analysed cryptographic construction.

### 2.6 Hash-to-Walk

The proposed HashToWalk component uses SHAKE256 as a deterministic input-expansion primitive.

Its purpose is to map structured inputs into reproducible walks over the relevant mathematical structures.

The implementation must specify:

- Input encoding.
- Domain separation.
- Parameter selection.
- Deterministic expansion.
- Walk construction.
- Output encoding.
- Reproducibility and test vectors.

Hash-to-walk is a construction to be specified and verified, not an assertion that arbitrary walks provide cryptographic security.

---

## 3. Design principles

The repository follows a deliberately minimal architecture.

### Standalone

The mathematical library must operate independently.

No mandatory database, server, external cryptographic provider, cloud service or vendor-specific runtime.

### Standard-library-first

The core implementation uses Go and the standard library.

No mandatory third-party dependencies.

No CGo requirement.

Optional integrations, if eventually needed, must remain outside the mathematical core.

### Unix-like primitives

Each package should perform a well-defined mathematical operation.

Packages should compose through explicit types and functions rather than hidden global state or framework-specific abstractions.

### Mathematical transparency

Important operations must expose their mathematical assumptions.

Avoid opaque abstractions that conceal:

- Moduli.
- Field characteristics.
- Arithmetic precision.
- Group membership.
- Equivalence relations.
- Norms.
- Determinants.
- Reduction maps.
- Security assumptions.

### Deterministic computation

Identical mathematical inputs and parameters should produce reproducible outputs.

Randomness must be explicit, documented and independently testable where required.

### Separation of concerns

The following must remain separate:

1. Mathematical primitives.
2. Arithmetic constructions.
3. Graph and geometric structures.
4. Cryptographic constructions.
5. Capability-system integration.
6. External interfaces.

The kernel must not become the authority for mathematical correctness.

---

## 4. Repository organization

The intended package organization is:

```text
isokey-math/
│
├── cmd/
│   └── isokey-math/
│
├── internal/
│   ├── algebra/
│   │
│   ├── bruhat_tits/
│   │
│   ├── lps/
│   │
│   ├── ramanujan/
│   │
│   ├── cayley_torus/
│   │
│   ├── isogeny/
│   │
│   ├── hash_to_walk/
│   │
│   └── verify/
│
├── model/
│
├── experiments/
│
├── docs/
│   ├── mathematics/
│   ├── architecture/
│   ├── specifications/
│   └── verification/
│
├── examples/
│
├── go.mod
├── LICENSE
└── README.md
```

This is the target architecture. Directories and packages that have not yet been implemented should not be interpreted as completed functionality.

### Package responsibilities

| Package | Responsibility |
|---|---|
| `algebra` | Finite fields, modular arithmetic, quaternions |
| `bruhat_tits` | Local lattices, tree geometry, arithmetic embeddings |
| `lps` | LPS generators, projective groups, finite Cayley graphs |
| `ramanujan` | Spectral and Ramanujan-related constructions |
| `cayley_torus` | Cayley Torus Key Ring mathematics |
| `isogeny` | Isogeny arithmetic and mathematical operations |
| `hash_to_walk` | Deterministic hash-to-walk construction |
| `verify` | Mathematical invariant and construction verification |

`cmd` is intended to provide a small command-line interface over the mathematical primitives.

The CLI must not become a dependency of the mathematical packages.

---

## 5. Implementation status

The repository is under active mathematical development.

The following distinction is important: source-code presence does not establish mathematical completeness or cryptographic security.

| Component | Status |
|---|---|
| Finite-field arithmetic | Implemented primitives |
| Deterministic primality testing | Implemented primitive |
| Modular square roots | Implemented primitive |
| Hamilton quaternion arithmetic | Implemented primitive |
| LPS quaternion generators | Implemented; further verification required |
| Quaternion-to-finite-matrix reduction | Implemented |
| Projective matrix operations | Implemented; consolidation and testing required |
| Finite projective-group enumeration | Implemented; verification scope must remain explicit |
| Cayley graph construction | Implemented structural functionality |
| Connectivity and bipartiteness | Implemented |
| Spectral/Ramanujan verification | Outstanding |
| Bruhat–Tits lattice representation | Initial implementation |
| Bruhat–Tits tree structure | Initial implementation |
| Local quaternion embedding | Initial implementation |
| Tree–LPS arithmetic correspondence | In progress; not yet established |
| Cayley Torus Key Ring | Planned |
| Isogeny mathematical layer | Planned |
| HashToWalk | Planned |
| Integrated verification suite | Planned |
| Capability kernel | Outside this repository's current implementation scope |

The Bruhat–Tits implementation is particularly important.

The initial source files are:

```text
internal/bruhat_tits/
├── lattice.go
├── tree.go
├── embedding.go
└── lps_correspondence.go
```

These establish an initial implementation direction, not a completed proof of the LPS arithmetic quotient.

Before declaring the correspondence verified, the implementation must establish:

- Canonical lattice equivalence.
- Correct homothety normalization.
- Actual \(p+1\)-neighbor construction.
- Correct local matrix action.
- Precision and scale preservation.
- Group-action compatibility.
- Consistency with finite-field reduction.
- Correct behavior at arbitrary tree depth.

---

## 6. Verification philosophy

Verification is a first-class architectural component.

The project distinguishes four levels of confidence.

**Level 1 — Algebraic correctness**

Individual operations satisfy their defining identities.

Examples:

\[
N(qr)=N(q)N(r)
\]

\[
\det(\rho_p(q))=N(q)
\]

**Level 2 — Structural correctness**

Constructed objects satisfy their mathematical invariants.

Examples:

- Generator cardinality.
- Group closure.
- Projective equivalence.
- Graph regularity.
- Tree adjacency.
- Lattice homothety.

**Level 3 — Arithmetic correspondence**

Independent mathematical constructions agree under their specified maps.

Examples:

\[
\rho_p(qr)=\rho_p(q)\rho_p(r)
\]

and compatibility between quaternionic actions, local lattice transformations and finite reductions.

**Level 4 — Cryptographic security**

The final construction must have an independently justified security argument.

This includes the underlying computational assumptions, attack surface, parameter choices, key derivation, delegation, revocation and epoch handling.

## Appendix: Why This Architecture Matters for Post-Quantum Systems (Plain-Language Overview)

Standard post-quantum algorithms (like NIST's lattice schemes) secure basic encryption and signing, but they break several key-management features that blockchains and distributed systems rely on. Provided the math in this repository is independently audited and hardened, the `Isokey-math` architecture targets three practical bottlenecks:

1. **Non-Interactive Child & Stealth Keys (Post-Quantum HD Wallets):**
   * *The problem:* Standard post-quantum lattice keys cannot easily derive unlinkable child public keys (for users, roles, or single-use sessions) without touching the master private key.
   * *The design:* Using a commutative group action (`a * (b * E) = (a + b) * E` on a Cayley torus), any public node or smart contract can derive child public keys from a single root public key, while only the root holder can derive the matching private keys.

2. **Compact Key & Signature Sizes (~200 Bytes vs. Kilobytes):**
   * *The problem:* Standardized post-quantum keys and signatures are large (~2.5 KB to 40+ KB), making them expensive on blockchains and constrained networks.
   * *The design:* Isogeny constructions built on supersingular Ramanujan graphs (using the quaternion orders and right-order ideal steps $\mathcal{O}_R(I)$ in `order_new.go` and `ideal_new.go`) compress keys and signatures down to roughly ~200 bytes.

3. **Clean Key Revocation & Epoch Rotation:**
   * *The problem:* Most post-quantum setups rely on static keys without clean ways to expire or revoke delegated sub-keys.
   * *The design:* Separating the commutative key math from an acyclic authority graph (DAG) with epoch tags lets systems issue temporary, revocable role and session keys without replacing the root key.

### What Must Happen Before Production Use
This repository is a **research and verification kernel**, not production security software. Moving from research to live deployment requires:
* **Curve realization:** Connecting the quaternion orders and ideals (`internal/algebra/`) to supersingular elliptic curves over $\mathbb{F}_{p^2}$ with safe parameter choices.
* **Constant-time execution:** Replacing variable-time `math/big` operations with constant-time arithmetic to prevent timing side-channel leaks.
* **Independent security proofs:** Formal cryptographic review of the delegation and epoch-rotation mechanisms.


### Bruhat–Tits Tree Implementation Update — 22 December 2026

The Bruhat–Tits implementation has undergone a substantial structural expansion. The active implementation now includes finite-precision lattice representation and validation (`lattice.go`), index-\(p\) neighbor generation (`neighbors.go`), finite-precision homothety comparison (`homothety.go`), canonical adjacency determination (`adjacency.go`), and rooted tree construction with duplicate-vertex rejection, edge labels, and structural validation (`tree.go`). Regression coverage has also been developed for homothety equivalence, precision limitations, duplicate vertices, adjacency invariants, and multilevel tree expansion. This establishes a coherent research-level implementation of the initial Bruhat–Tits tree construction rather than merely a first-shell prototype. However, mathematical and computational verification remains in progress. In particular, the maximum reliable construction depth relative to initial \(p\)-adic precision must be established, adjacency decisions must reject unresolved competing candidates, and deeper branching and precision-boundary behavior require additional regression testing. The Go test suite has not yet been executed, so correctness has not been independently verified. The implementation remains a research and verification construction and must not be interpreted as a completed arithmetic correspondence with LPS or as production cryptographic software.

---

### Theoretical Post-Quantum Security Note

* **Quantum hardness basis:** The underlying algebraic foundation—isogeny-based group actions backed by maximal quaternion orders, ideal class arithmetic, and supersingular Ramanujan expander graphs—resists Shor’s algorithm, as no polynomial-time quantum algorithm is known for the general supersingular isogeny path or endomorphism ring problems.
* **Immunity to SIDH/SIKE torsion attacks:** Because the Cayley Torus derivation model operates via a group action without exposing auxiliary torsion-point images ($\phi(P), \phi(Q)$), it avoids the Castryck–Decru / Maino–Martindale torsion-point attacks that broke SIDH/SIKE.
* **Kuperberg subexponential bound & parameter scaling:** Any commutative (abelian) group action is subject to Kuperberg’s subexponential quantum hidden-shift algorithm ($L_{1/2}$ complexity). Achieving true 128-bit post-quantum security in a commutative torus instantiation therefore requires larger base primes (typically $p \approx 2^{2048}$–$2^{4096}$, yielding ~256–512 byte elements) than non-commutative quaternion-isogeny signatures, alongside a formal security reduction proving collusion resistance across multi-hop causal delegations.

