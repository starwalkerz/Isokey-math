# Cayley Torus Key Ring

**Project:** `isokey-math`  
**Specification:** 0.1.0  
**Status:** Research construction  
**Implementation status:** Algebraic groundwork in progress; key-ring construction not yet implemented

---

## 1. Objective

Define the Cayley Torus Key Ring as an independent algebraic structure for organizing cryptographic derivation, hierarchical key relationships and public representations.

The construction must support, subject to independently established mathematical conditions:

- A precisely defined derivation group.
- Deterministic hierarchical derivation.
- Composable derivation.
- Public-object derivation.
- Separation of private derivation material and public representations.
- Epoch-dependent capability validity.
- Independent revocation.
- Compatibility with replaceable cryptographic substrates.

The key-ring construction must not depend on the existence of an LPS graph. It must not assume that a finite arithmetic quotient of the Bruhat–Tits tree is itself an algebraic torus.

The intended architecture is:

```text
              KEY RING
                  |
                  v
            DERIVATION GROUP
                  |
                  v
             GROUP ACTION
                  |
                  v
          PUBLIC REPRESENTATION
```

The authority system is a separate layer.

The mathematical structures underlying each component must be specified independently before they are connected.

## 2. Position in Isokey Math

The repository develops its mathematics in distinct layers.

```text
                ISOKEY MATH
                     |
                     v
               BRUHAT–TITS TREE
                     |
                     v
            LOCAL ARITHMETIC GEOMETRY
                     |
                     v
             QUATERNIONIC ARITHMETIC
                     |
                     v
                LPS / RAMANUJAN
                     |
                     v
             FINITE CAYLEY STRUCTURES
                     |
                     |  Independent research
                     v
             CAYLEY TORUS KEY RING
                     |
                     v
              ISOGENY MATHEMATICS
                     |
                     v
                HASH-TO-WALK
                     |
                     v
              CAPABILITY KERNEL
```

This diagram expresses architectural relationships and research direction. It does not assert that every adjacent layer is connected by an established homomorphism, isomorphism or algebraic action.

The following distinctions are mandatory:

1. The Bruhat–Tits tree is an infinite geometric object.
2. An arithmetic quotient is a separately defined object.
3. An LPS graph is a finite graph constructed under specific arithmetic hypotheses.
4. A Cayley graph is defined by a group and a generating set.
5. An algebraic torus is an algebraic group.
6. A finite abelian group is an abstract group.
7. An isogeny action is a separately defined mathematical operation.

No one of these objects automatically establishes the existence or properties of another.

## 3. Terminology

The term **Cayley Torus Key Ring** is the project name for the proposed construction.

It is not yet a claim that the implemented object is an algebraic torus.

Three concepts must remain distinct.

### 3.1 Cayley graph

For a group \(G\) and a generating set \(S\), the Cayley graph is:

\[
\operatorname{Cay}(G,S).
\]

Its vertices are the elements of \(G\), with edges determined by multiplication by generators.

For an additive group:

\[
E=\{(a,a+s):a\in G,\ s\in S\}.
\]

For an undirected graph, the generating set must be inverse-closed:

\[
S=-S.
\]

Connectivity follows when:

\[
\langle S\rangle=G.
\]

A Cayley graph represents group transitions. It does not, by itself, establish a cryptographic operation.

### 3.2 Algebraic torus

An algebraic torus \(T\) over a field \(K\) is an algebraic group that becomes isomorphic over an algebraic closure to:

\[
T_{\overline K}\cong \mathbb G_m^n.
\]

Its defining data include its field of definition, splitting field, character lattice, cocharacter lattice and Galois action.

A finite subgroup of rational points is not automatically a cryptographically suitable derivation group.

### 3.3 Finite abelian group

A finite abelian group \(A\) admits a decomposition:

\[
A\cong
\mathbb Z/n_1\mathbb Z
\times\cdots\times
\mathbb Z/n_k\mathbb Z.
\]

This supplies a possible abstract foundation for commutative derivation.

It does not, on its own, establish an algebraic torus or a secure public-key construction.

The research must determine whether the final construction is:

1. An actual algebraic torus.
2. A finite abelian group with a Cayley representation.
3. A rigorously defined combination of both.

Until this is established, the term remains architectural terminology.

## 4. Abstract derivation group

Introduce a finite abelian group:

\[
A.
\]

Use additive notation, with identity \(0_A\) and operation:

\[
+:A\times A\rightarrow A.
\]

The group must satisfy:

- Closure.
- Associativity.
- Identity.
- Inverses.
- Commutativity.

Thus:

\[
a+b=b+a
\]

for every \(a,b\in A\).

The group is the abstract derivation domain.

No particular representation is mandated at this stage.

Candidate representations include:

- Integer vectors modulo specified orders.
- Products of cyclic groups.
- Ideal class groups.
- Other explicitly constructed finite abelian groups.

The implementation must distinguish the abstract group from its computational representation.

An integer vector is not the group itself. It is an encoding of a group element under a specified representation.

## 5. Cayley representation

Let:

\[
S\subseteq A
\]

be a generating set.

The Cayley graph is:

\[
\operatorname{Cay}(A,S).
\]

Its vertex set is:

\[
V=A.
\]

Its directed transition relation is:

\[
E=\{(a,a+s):a\in A,\ s\in S\}.
\]

For an undirected graph, require:

\[
S=-S.
\]

The graph is connected precisely when:

\[
\langle S\rangle=A.
\]

The degree must be computed from distinct neighbours, not merely the number of entries supplied in a generating-set representation.

The graph supplies a deterministic representation of elementary group transitions.

It does not establish that a generator represents an isogeny, a cryptographic operation or an authorized delegation.

Those properties require separate constructions.

## 6. Group action and public derivation

Let \(X\) be a mathematically specified set of public objects.

Define an action:

\[
\rho:A\times X\rightarrow X.
\]

The action must satisfy:

\[
\rho(0_A,x)=x
\]

and:

\[
\rho(a+b,x)=\rho(a,\rho(b,x)).
\]

Write:

\[
a*x=\rho(a,x).
\]

Given a public base object \(E_0\) and derivation element \(r\in A\), define:

\[
E_r=r*E_0.
\]

This notation means application of a specified group action, not ordinary scalar multiplication.

### 6.1 Composition

For \(r_1,r_2\in A\):

\[
r_2*(r_1*E)
=
(r_1+r_2)*E.
\]

Because \(A\) is abelian:

\[
r_1*(r_2*E)
=
r_2*(r_1*E).
\]

These identities are fundamental requirements of the proposed derivation mechanism.

The implementation must fix one composition convention and use it consistently.

### 6.2 Action properties

The following properties must not be conflated:

- Well-definedness.
- Faithfulness.
- Freeness.
- Transitivity.
- Compatibility with the chosen public representation.

For an action on \(X\), the stabilizer of \(x\) is:

\[
\operatorname{Stab}_A(x)
=
\{a\in A:a*x=x\}.
\]

A free action has trivial stabilizers.

A faithful action has trivial kernel as a group action.

A transitive action has a single orbit.

The exact properties required depend on the intended derivation construction.

In particular, if different group elements produce the same public object, the public representation does not uniquely identify the derivation element. The implications for key separation and verification must be established rather than ignored.

### 6.3 Hierarchical derivation

Let an administrator possess:

\[
r_{\mathrm{admin}}\in A.
\]

Let a child derivation offset be:

\[
\delta_i\in A.
\]

Define:

\[
r_i=r_{\mathrm{admin}}+\delta_i.
\]

Then:

\[
E_i=r_i*E_0.
\]

By the group action property:

\[
E_i=\delta_i*E_{\mathrm{admin}}.
\]

For a deeper hierarchy:

\[
r_{\mathrm{child}}
=
r_{\mathrm{parent}}+\delta_{\mathrm{child}}.
\]

This provides composable mathematical derivation.

It does not authorize delegation.

The authority layer must independently determine whether the parent may issue the child capability and whether the corresponding offset may be disclosed or used.

### 6.4 Public derivation requirements

A group action does not automatically provide a useful public-key derivation mechanism.

The construction must establish:

- Which action inputs are public.
- Which inputs are private.
- Whether the action can be evaluated from public representations.
- Whether public derivation reveals private derivation material.
- Whether different derivation elements can produce identical public objects.
- Whether parent and child public representations can be independently verified.

These are separate mathematical and security obligations.

## 7. Isogeny-based realization

The initial research direction is an isogeny-based realization.

A candidate mathematical framework is the action of an imaginary quadratic ideal class group on an appropriately defined set of oriented supersingular elliptic curves.

Let:

\[
\mathcal O
\]

be an explicitly specified imaginary quadratic order.

Its ideal class group is:

\[
\operatorname{Cl}(\mathcal O).
\]

This is a finite abelian group.

A candidate derivation group is:

\[
A=\operatorname{Cl}(\mathcal O).
\]

A suitable class-group action may be written:

\[
\operatorname{Cl}(\mathcal O)\times X
\longrightarrow X.
\]

Here \(X\) must be precisely defined.

It is not sufficient to say merely that \(X\) is a collection of supersingular elliptic curves.

The specification must identify:

- The curves and their equivalence relation.
- The orientation.
- The relevant endomorphism order.
- The field of definition.
- The ideal classes acting on the objects.
- The conditions under which the action is defined.
- The composition convention.

For an ideal class:

\[
[\mathfrak a]\in\operatorname{Cl}(\mathcal O),
\]

write:

\[
[\mathfrak a]*E.
\]

Compatibility with ideal multiplication must be established:

\[
[\mathfrak a][\mathfrak b]*E
=
[\mathfrak a]*([\mathfrak b]*E).
\]

The action must be shown to be well-defined under the stated equivalence relations.

### 7.1 CSIDH reference model

CSIDH may serve as an initial computational reference for investigating commutative supersingular isogeny actions.

It is a reference model, not the definition of the key ring.

Its historical parameters and security assumptions must not be treated as current security guarantees.

The following must remain separate:

- Abstract group definition.
- Ideal class representation.
- Curve representation.
- Isogeny computation.
- Public-key encoding.
- Security assumptions.

No isogeny operation may be inferred from LPS generators.

No cryptographic property follows merely from the existence of a class-group action.

### 7.2 Proof obligations

An isogeny realization must establish:

1. The imaginary quadratic order.
2. Its discriminant.
3. The relevant ideal class group.
4. The group operation.
5. The action domain.
6. The action's well-definedness.
7. The identity property.
8. The composition property.
9. Commutativity.
10. The relationship between abstract group elements and computational representations.
11. The conditions for freeness or transitivity, if claimed.
12. The correctness of public-object derivation.

Numerical experiments can support these investigations but cannot replace mathematical proofs.

## 8. Quaternionic arithmetic and ideal theory

The repository contains an independent quaternionic arithmetic research track.

The existing Hamilton quaternion implementation must remain a distinct primitive.

Generalized quaternion arithmetic is developed separately, using:

\[
B_{a,b}=(-a,-b)_{\mathbb Q}.
\]

For:

\[
q=x_0+x_1i+x_2j+x_3k,
\]

with:

\[
i^2=-a,\qquad
j^2=-b,\qquad
ij=k=-ji,
\]

the reduced norm is:

\[
N(q)=x_0^2+ax_1^2+bx_2^2+abx_3^2.
\]

The generalized algebra provides a basis for studying orders and ideal structures.

The intended mathematical progression is:

```text
GENERAL QUATERNION ALGEBRA
          |
          v
INTEGRAL LATTICES
          |
          v
QUATERNION ORDERS
          |
          v
LEFT / RIGHT IDEALS
          |
          v
IDEAL ARITHMETIC
          |
          v
CLASSIFICATION AND CORRESPONDENCES
```

This is a separate arithmetic construction from the imaginary quadratic ideal class group used in the proposed isogeny realization.

The two must not be conflated.

In particular:

- A quaternion order is not an imaginary quadratic order.
- A quaternion ideal class set is not automatically the desired isogeny class group.
- Quaternionic ideal multiplication does not automatically define the required public-object action.
- A quaternionic algebra does not automatically define an algebraic torus.

The mathematical relationship between these structures must be established explicitly if the construction eventually requires one.

### 8.1 Quaternionic arithmetic proof obligations

The quaternionic research track must establish:

- Algebra multiplication and associativity.
- Conjugation.
- Reduced norm and trace.
- Norm multiplicativity.
- Integral lattice representation.
- Lattice membership.
- Order closure.
- Order discriminants.
- Ideal closure.
- Ideal norms.
- Left and right order definitions.
- Ideal multiplication.
- Any claimed ideal-class correspondence.

A function that is not yet mathematically implemented must remain marked as outstanding.

The existence of a source file does not establish that the corresponding arithmetic operation is complete.

## 9. Relationship to the Bruhat–Tits tree

The Bruhat–Tits tree remains a foundational geometric structure in Isokey Math.

For the relevant local group, the tree is studied through the geometry of lattices and their homothety classes.

The arithmetic quotient and the Cayley Torus Key Ring are distinct mathematical objects.

The repository's intended research direction is to establish mathematically justified correspondences between:

- Local quaternionic arithmetic.
- Bruhat–Tits lattice geometry.
- Arithmetic group actions.
- Finite LPS constructions.
- The proposed derivation group.

A possible group homomorphism:

\[
\phi:A\rightarrow G
\]

must preserve the group operation claimed by the construction.

A graph isomorphism, group homomorphism, group action and isogeny correspondence are different mathematical statements.

Each requires its own definition and proof.

The following implications are prohibited unless independently established:

\[
\operatorname{Cay}(A,S)
\ne
\Gamma\backslash\mathcal T_p
\]

as a general identity.

Likewise:

- A finite arithmetic quotient is not automatically a torus.
- A Ramanujan property does not imply cryptographic security.
- Spectral properties do not transfer automatically between different structures.
- A Cayley graph does not establish an isogeny action.

The key ring must remain mathematically definable without the LPS construction.

## 10. Algebraic torus research

A further research question is whether the proposed finite abelian derivation group can be obtained naturally from rational points of an algebraic torus.

Investigate:

\[
T(K)
\]

for a specified algebraic torus \(T\) over a specified field \(K\).

The research must identify:

- The defining field.
- The splitting field.
- The character lattice.
- The cocharacter lattice.
- The Galois action.
- The rational-point group.
- Any finite subgroup under consideration.
- Its relationship to the proposed derivation group.

If an isomorphism exists:

\[
A\cong H\subseteq T(K),
\]

it must be constructed explicitly.

If it does not exist under the chosen hypotheses, the project must not claim that the key ring is an algebraic torus.

The name Cayley Torus must not substitute for this proof.

## 11. Delegation and authority separation

The key ring supplies derivation mathematics.

It does not define authority.

Let the authority structure be:

\[
D=(V_D,E_D).
\]

Here:

- \(V_D\) contains authority identities.
- \(E_D\) contains directed delegation relationships.

The authority structure must be a directed acyclic graph.

Each delegation event must be explicitly authorized.

The derivation offset:

\[
\delta_i
\]

and the authority decision to issue it must remain separate.

The authority layer must retain independent control over:

- Issuance.
- Delegation.
- Capability constraints.
- Epoch rotation.
- Revocation.
- Signature verification.
- Expiration.
- Authority validation.

A successful mathematical derivation must never imply authorization.

The authority system must remain independent of the particular mathematical or cryptographic substrate used to derive public representations.

## 12. Epochs and revocation

Introduce an epoch:

\[
e\in\mathbb N.
\]

Each issued capability is associated with an epoch.

Represent a capability as:

\[
C_i=(id_i,r_i,e_i,\sigma_i),
\]

where:

- \(id_i\) is the capability identifier.
- \(r_i\) is its derivation reference.
- \(e_i\) is its issuance epoch.
- \(\sigma_i\) is its authorization signature.

Verification must evaluate:

1. Signature validity.
2. Issuer authority.
3. Epoch validity.
4. Revocation status.
5. Delegation constraints.

Revocation must be represented by an independently verifiable signed record.

An epoch change does not erase historical mathematical derivation elements.

It changes their authority validity according to the policy implemented by the separate authority kernel.

The mathematical group must not contain hidden authority state.

## 13. Computational implementation

The Cayley Torus Key Ring must eventually support the following mathematical operations.

| Primitive | Required operation |
|---|---|
| Group | Construct finite abelian group |
| Group | Verify identity and inverses |
| Group | Verify associativity |
| Group | Verify commutativity |
| Representation | Encode and decode elements |
| Cayley | Construct generating set |
| Cayley | Construct graph |
| Cayley | Verify connectivity |
| Cayley | Verify degree |
| Action | Apply derivation element |
| Action | Verify identity |
| Action | Verify composition |
| Action | Verify commutativity |
| Action | Examine stabilizers |
| Isogeny | Represent ideal classes |
| Isogeny | Verify class-group operations |
| Isogeny | Test public-object derivation |
| Verification | Record assumptions and parameters |

Each computational experiment must record:

- Parameters.
- Mathematical representation.
- Input.
- Output.
- Arithmetic precision, where applicable.
- Verification results.
- The assumptions under which the result is valid.

Numerical verification must never be presented as a substitute for mathematical proof.

### 13.1 Required action properties

For an action of \(A\) on \(X\), test:

\[
0_A*E=E
\]

\[
(a+b)*E=a*(b*E)
\]

\[
a*(b*E)=b*(a*E)
\]

\[
(a+(-a))*E=E.
\]

These tests establish computational consistency with the specified group action.

They do not establish cryptographic security.

## 14. Repository organization

The current repository architecture separates mathematical primitives and research constructions.

The relevant logical organization is:

```text
isokey-math/
|
+-- internal/
|   |
|   +-- algebra/
|   |   +-- field.go
|   |   +-- quaternion.go
|   |   +-- quaternion_general.go
|   |   +-- order.go
|   |   +-- ideal.go
|   |
|   +-- bruhat_tits/
|   |   +-- lattice.go
|   |   +-- tree.go
|   |   +-- embedding.go
|   |   +-- lps_correspondence.go
|   |
|   +-- lps/
|   |
|   +-- cayley_torus/
|   |
|   +-- isogeny/
|   |
|   +-- hash_to_walk/
|   |
|   +-- verify/
|
+-- docs/
|   +-- mathematics/
|   +-- architecture/
|   +-- specifications/
|   +-- verification/
|
+-- experiments/
|
+-- examples/
|
+-- README.md
+-- go.mod
+-- LICENSE
```

This is a logical architecture. A listed directory or proposed source file must not be interpreted as completed functionality merely because it appears in the architecture.

### Package responsibilities

| Package | Responsibility |
|---|---|
| `algebra` | Finite fields, modular arithmetic, quaternion arithmetic, orders and ideal primitives |
| `bruhat_tits` | Local lattices, tree geometry and arithmetic embeddings |
| `lps` | LPS generators, projective groups and finite Cayley graphs |
| `cayley_torus` | Finite abelian derivation groups, Cayley representations and key-ring mathematics |
| `isogeny` | Ideal class groups, isogeny actions and public-object derivation |
| `hash_to_walk` | Deterministic hash-to-walk construction |
| `verify` | Mathematical invariant and construction verification |

The `cayley_torus` and `isogeny` packages must not be populated with placeholder operations that imply unproved mathematical functionality.

The mathematical core must remain:

- Go.
- Standard library only.
- Deterministic.
- Independently testable.
- Free of mandatory external dependencies.

Optional implementations must not contaminate the core.

## 15. Current implementation boundary

The repository already has an arithmetic and geometric foundation under development.

The following distinction is essential:

**Implemented mathematical primitives are not equivalent to a completed Cayley Torus construction.**

The current development includes:

- Finite-field arithmetic.
- Deterministic primality testing.
- Modular arithmetic.
- Hamilton quaternion arithmetic.
- Generalized rational quaternion arithmetic under development.
- Integral lattice and quaternion-order construction under development.
- Quaternion ideal arithmetic under development.
- LPS quaternion generators.
- Projective matrix operations.
- Finite projective-group construction.
- Finite Cayley graph construction.
- Initial Bruhat–Tits lattice and tree structures.
- Initial local embedding and LPS correspondence work.

The following remain research or implementation targets:

| Component | Status |
|---|---|
| Finite-field arithmetic | Implemented primitives |
| Hamilton quaternion arithmetic | Implemented primitive |
| Generalized quaternion algebra | Research implementation |
| Integral lattice and order arithmetic | Research implementation |
| Quaternion ideal arithmetic | Incomplete; multiplication and right-order operations require further work |
| Bruhat–Tits tree | Initial implementation |
| Local quaternion embedding | Initial implementation |
| LPS construction | Implemented; further verification required |
| Finite projective groups | Implemented; verification scope must remain explicit |
| Finite Cayley graphs | Structural implementation |
| Spectral/Ramanujan verification | Outstanding |
| Tree–LPS arithmetic correspondence | Not yet established |
| Finite abelian derivation group | Not yet implemented |
| Cayley Torus Key Ring | Not yet implemented |
| Algebraic torus realization | Open research |
| Isogeny class-group action | Not yet implemented |
| Public-object derivation | Not yet implemented |
| HashToWalk | Not yet implemented |
| Capability kernel | Outside this repository's current implementation scope |

The exact status must be updated as source code and tests are completed.

Source-code presence alone does not establish mathematical completeness.

## 16. Verification requirements

Verification must be performed in layers.

### Level 1 — Algebraic correctness

Individual operations satisfy their defining identities.

Examples:

\[
N(qr)=N(q)N(r)
\]

and:

\[
\det(\rho_p(q))=N(q).
\]

### Level 2 — Structural correctness

Constructed objects satisfy their mathematical invariants.

Examples:

- Group closure.
- Lattice membership.
- Order closure.
- Ideal closure.
- Projective equivalence.
- Graph regularity.
- Tree adjacency.

### Level 3 — Arithmetic correspondence

Independent constructions agree under explicitly defined maps.

For example:

\[
\rho_p(qr)=\rho_p(q)\rho_p(r).
\]

Correspondence between quaternionic actions, local lattice transformations and finite reductions must be tested under their stated hypotheses.

### Level 4 — Cryptographic security

The final cryptographic construction requires an independent security argument.

This must cover:

- Computational assumptions.
- Parameter choices.
- Key derivation.
- Public representations.
- Delegation.
- Revocation.
- Epoch handling.
- Relevant attack models.

Neither algebraic correctness nor graph expansion establishes cryptographic security.

## 17. Open research questions

The following questions remain open and must remain visible in the specification.

1. Can the proposed derivation group be realized naturally as rational points of a suitable algebraic torus?
2. Can its Cayley representation be connected rigorously to the arithmetic quotient of the Bruhat–Tits tree?
3. Can the derivation group act through a mathematically compatible isogeny construction?
4. Which action properties are required: freeness, transitivity, faithfulness or some combination?
5. How should the quaternionic order and ideal research relate, if at all, to the isogeny class-group construction?
6. Can hierarchical derivation avoid exposing unintended authority or compromising parent-child separation?
7. Which algebraic structures remain invariant when the cryptographic substrate changes?
8. Which properties must be preserved if the initial CSIDH reference model is replaced?
9. Can the proposed public derivation mechanism be made composable without exposing private derivation material?
10. What exact mathematical relationship, if any, connects the Cayley Torus Key Ring with the LPS and Bruhat–Tits constructions?

These questions must not be answered by architectural analogy.

Each requires a mathematical construction and proof.

## 18. Acceptance criteria

The Cayley Torus Key Ring is accepted as a mathematical construction only when:

1. Its underlying group is explicitly defined.
2. Its group axioms are established.
3. Its computational representation is unambiguous.
4. Its Cayley graph is correctly constructed.
5. Its public-object action is formally defined.
6. Its action axioms are established.
7. Its required action properties are proved.
8. Hierarchical derivation is compositionally valid.
9. Public derivation and private derivation material are properly separated.
10. The isogeny realization, if claimed, is established.
11. Any algebraic-torus interpretation is independently established.
12. Its relationship to the Bruhat–Tits tree and arithmetic quotient is proved where claimed.
13. Its separation from authority semantics is maintained.
14. Its computational implementation passes the corresponding property tests.
15. Its cryptographic security claims are independently justified.

Until these conditions are met, the construction remains a research specification.

## 19. Architectural invariants

### Invariant 1 — Mathematical independence

The key ring must have a valid abstract definition without requiring an LPS quotient.

### Invariant 2 — Composability

Derivation operations must respect the underlying group operation.

### Invariant 3 — Commutativity

The proposed derivation action must satisfy its explicitly established commutative group laws.

### Invariant 4 — Acyclic authority

Delegation remains a separate directed acyclic structure.

### Invariant 5 — Replaceable cryptography

The authority model must not depend on CSIDH, a particular isogeny construction or a particular future cryptographic primitive.

### Invariant 6 — No inherited security claims

Neither algebraic structure, spectral expansion nor acyclicity independently proves resistance to quantum attacks.

### Invariant 7 — Independent mathematical verification

No correspondence between mathematical layers may be asserted merely because the implementation connects their source-code packages.

### Invariant 8 — No premature construction claims

A research implementation, numerical experiment or incomplete primitive must not be described as a completed mathematical construction.

## 20. Position in the overall architecture

The intended architecture is:

```text
             BRUHAT–TITS TREE
                     |
                     v
          QUATERNIONIC ARITHMETIC
                     |
                     v
             LPS / RAMANUJAN
                     |
                     |
          Independent correspondence
          research, where established
                     |
                     v
          CAYLEY TORUS KEY RING
                     |
                     v
             ISOGENY REALIZATION
                     |
                     v
                HASH-TO-WALK
                     |
                     v
             ISOKEY AUTHORITY KERNEL
```

This diagram expresses the intended research architecture, not established mathematical maps between every layer.

The Cayley Torus Key Ring remains independently defined.

The Bruhat–Tits tree remains foundational to the geometric research.

The LPS construction remains a separate arithmetic and graph-theoretic construction.

The isogeny realization remains a replaceable cryptographic research direction.

The authority kernel remains responsible for authorization, delegation, epoch validity and revocation.

**The next research document is `ISOGENY_ACTION.md`.**
