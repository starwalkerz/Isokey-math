# Isokey Mathematical Foundations

**Project:** isokey-math  
**Specification:** 0.1.0  
**Implementation language:** Go  
**License:** MIT  
**Status:** Initial mathematical research specification

## 1. Purpose

Isokey investigates an isogeny-based hierarchical cryptographic construction using:

- Bruhat–Tits trees as foundational mathematical geometry.
- Arithmetic Ramanujan quotients as finite graph structures.
- Cayley Torus Key Rings as hierarchical mathematical key organisation.
- Isogeny-based cryptographic operations.
- SHAKE256 HashToWalk as a proposed deterministic mapping mechanism.

The objective is to establish a mathematically sound construction before implementing the Isokey authority kernel.

This specification distinguishes established mathematics, proposed constructions, computational observations and unproven hypotheses.

## 2. Architectural separation

Isokey contains two independent architectural domains.

### 2.1 Mathematical substrate

The mathematical substrate defines the underlying structures, operations and cryptographic assumptions.

### 2.2 Authority architecture

The authority architecture defines:

- Root administration.
- Identity.
- Capability issuance.
- Delegation.
- Acyclic authority provenance.
- Epoch rotation.
- Signed revocation.
- Usage records.

The mathematical key structure and authority DAG must not be conflated.

The authority architecture must remain valid if the cryptographic substrate is replaced.

Conversely, replacing the authority implementation must not silently alter the mathematical definitions.

## 3. Bruhat–Tits foundation

The initial mathematical construction uses a Bruhat–Tits tree associated with a specified reductive algebraic group over a non-Archimedean local field.

The specification must establish:

1. The local field.
2. Its valuation.
3. Its residue field.
4. The algebraic group.
5. The building or tree associated with the group.
6. Vertex definitions.
7. Edge definitions.
8. Group actions.
9. Stabilizers.
10. Finite truncation conventions.

The tree must be defined mathematically before finite computational representations are accepted.

A finite truncation must never be represented as the complete infinite tree.

## 4. Ramanujan quotient

The construction investigates arithmetic quotients of the selected Bruhat–Tits tree.

The specification must identify:

- The acting arithmetic group.
- The subgroup defining the quotient.
- The quotient construction.
- The resulting graph.
- Its degree and connectivity.
- Its spectral properties.
- Conditions establishing the Ramanujan property.

For a connected d-regular graph, the usual Ramanujan bound for nontrivial adjacency eigenvalues is:

\[
|\lambda|\leq 2\sqrt{d-1}
\]

The appropriate treatment of trivial eigenvalues, particularly for bipartite graphs, must be explicit.

Numerical eigenvalue calculations are computational evidence, not proofs of an arithmetic quotient or an infinite graph-family theorem.

## 5. Cayley Torus Key Rings

Cayley Torus Key Rings are the proposed mathematical organisation of hierarchical key relationships.

Their definition must specify:

1. The underlying algebraic torus.
2. The base field or ring.
3. The rational points.
4. The relevant finite subgroup, if applicable.
5. The generating set.
6. Group operations.
7. Key-ring representation.
8. Parent-child mathematical relationships.
9. Composition and inverse operations.
10. Any restrictions on admissible transitions.

A Cayley graph is defined by a group and generating set.

The authority DAG is a separate directed relation.

No equivalence between these structures is assumed.

## 6. Isogeny construction

The initial cryptographic research direction retains the proposed CSIDH-512 construction.

The specification must establish:

- The precise elliptic curve.
- The underlying finite field.
- The field characteristic.
- The relevant endomorphism structure.
- The isogeny class.
- The permitted isogenies.
- The group action.
- Public-key representation.
- Secret-key representation.
- Key agreement or derivation.
- Canonical encoding.
- Validation.
- Concrete security assumptions.

The previously discussed 74-coordinate exponent-vector proposal is retained as a research parameter.

It is not, by itself, a complete cryptographic protocol or a security proof.

## 7. Exponent-vector proposal

Initial research parameters:

| Parameter | Value |
|---|---:|
| Dimension | 74 |
| Base minimum | -5 |
| Base maximum | 5 |
| Root minimum | -2 |
| Root maximum | 2 |
| Delegation offset minimum | -3 |
| Delegation offset maximum | 3 |

The relationship:

\[
[-2,2]+[-3,3]=[-5,5]
\]

establishes that a root coordinate plus one permitted offset remains within the proposed base interval.

Repeated delegation requires a separately specified mathematical rule.

No clipping, modular reduction, rejection sampling or other operation may be introduced without justification.

## 8. SHAKE256 HashToWalk

SHAKE256 is the proposed extendable-output function for deterministic mapping.

The actual HashToWalk construction remains to be specified.

It must establish:

- Input transcript.
- Canonical encoding.
- Domain separation.
- Versioning.
- Output length.
- Mapping to admissible generators.
- Bias treatment.
- Exceptional-state handling.
- Determinism.
- Intended security properties.

An arbitrary modulo operation over XOF output is not automatically an unbiased or secure mapping.

## 9. Formal proof obligations

The mathematical research must establish:

1. Existence and properties of the selected Bruhat–Tits tree.
2. Well-definedness of the arithmetic group action.
3. Well-definedness of the quotient.
4. Required Ramanujan properties.
5. Existence and properties of the selected torus.
6. Correctness of Cayley Torus Key Ring operations.
7. Correctness of the isogeny construction.
8. Correctness of the key agreement or derivation mechanism.
9. Compatibility between mathematical key organisation and the independent authority DAG.
10. Security assumptions and applicable reductions.

## 10. Computational verification

Every experiment must record:

- Mathematical input.
- Parameters.
- Algorithm and version.
- Expected result.
- Actual result.
- Numerical precision.
- Reproducibility information.
- Known limitations.

Computational results must never be presented as universal mathematical proofs.

## 11. Implementation policy

The standalone utility uses:

- Go.
- Standard library wherever possible.
- MIT licensing.
- Explicit mathematical types.
- Deterministic experiments.
- JSON input and output.
- Independent test modules.

The mathematical implementation must precede the authority kernel.

## 12. Acceptance principle

No component is accepted merely because it compiles.

Acceptance requires mathematical definition, appropriate proof, computational verification and explicit documentation of unresolved assumptions.

**Isokey is to be derived from its mathematical construction, not designed around implementation convenience.**