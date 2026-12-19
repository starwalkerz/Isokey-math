
# Mathematical Foundation

**Project:** isokey-math
**Specification:** 0.1.0
**Status:** Research construction

## 1. Objective

Establish the mathematical foundations of Isokey by defining its three principal structures independently and identifying which relationships between them can be rigorously established.

The three structures are:

1. The Bruhat-Tits tree and its arithmetic group actions.
2. Finite arithmetic Ramanujan quotients, initially using the LPS construction.
3. The Cayley Torus Key Ring, initially investigated through a class-group action and CSIDH.

The objective is not to force these structures into a single algebraic object.

The objective is to determine whether they admit mathematically justified connections while preserving their independent definitions.

The following distinction is mandatory:

- A theorem is a mathematical result under stated hypotheses.
- A computational result verifies a finite calculation.
- A conjecture is an unproved mathematical proposition.
- An architectural decision defines system organization.
- A cryptographic security claim requires a separate security argument.

No category may be substituted for another.

## 2. Mathematical notation

The following notation is used throughout.

| Symbol | Meaning |
|---|---|
| p | Bruhat-Tits tree degree parameter |
| q | LPS congruence and reduction prime |
| r | Optional quaternion ramification parameter |
| K_p | Local field Q_p |
| T_p | Bruhat-Tits tree of PGL_2(Q_p) |
| B | Definite quaternion algebra |
| O_B | Quaternion order |
| Gamma | Arithmetic subgroup |
| F_q | Finite field with q elements |
| O_K | Quadratic order |
| Cl(O_K) | Ideal class group |
| A | Abstract finite abelian derivation group |
| X | Public-object action domain |
| D | Authority directed acyclic graph |

These parameters are independent unless a theorem explicitly imposes a relationship.

In particular:

    p_tree != p_CS​IDH

is the default assumption.

Likewise:

    q_LPS != p_CS​IDH

and:

    r_quaternion != q_LPS

unless a separately justified construction establishes otherwise.

## 3. Bruhat-Tits tree

### 3.1 Local field

Let p be a prime.

Define:

    K_p = Q_p

with valuation ring:

    Z_p

and residue field:

    F_p = Z_p / p Z_p

The Bruhat-Tits tree is associated with:

    G_p = PGL_2(Q_p)

### 3.2 Vertices

A vertex corresponds to a homothety class of rank-two Z_p-lattices in Q_p^2.

Let L be such a lattice.

Two lattices are equivalent when:

    L' = aL

for some:

    a in Q_p^*

The vertex set is:

    V(T_p) = { [L] }

### 3.3 Edges

Two distinct vertices [L] and [L'] are adjacent if representatives can be chosen such that:

    pL subsetneq L' subsetneq L

Equivalently:

    L/L' ~= F_p

The resulting graph is a tree.

Every vertex has exactly:

    p + 1

neighbours.

Therefore:

    degree(T_p) = p + 1

### 3.4 Group action

The group:

    PGL_2(Q_p)

acts on the tree through its action on lattices.

The stabilizer of the standard vertex is:

    PGL_2(Z_p)

Consequently:

    V(T_p) ~= PGL_2(Q_p) / PGL_2(Z_p)

The tree is infinite, connected and has no cycles.

This is the foundational geometric substrate.

## 4. Quaternion arithmetic

### 4.1 Quaternion algebra

Let:

    B / Q

be a quaternion algebra.

Its ramification set consists of places where the local algebra is a division algebra.

For a definite quaternion algebra over Q, the real place is ramified.

The number of ramified places is even.

A definite quaternion algebra ramified at:

    {r, infinity}

is split at every finite prime other than r.

For a prime p different from r:

    B tensor_Q Q_p ~= M_2(Q_p)

This establishes a local splitting.

It does not, by itself, establish a particular arithmetic graph.

### 4.2 Reduced norm

Define:

    Nrd : B -> Q

and:

    Trd : B -> Q

The reduced norm and reduced trace are intrinsic algebraic operations.

For an element alpha in an order O_B, the arithmetic construction must verify:

- Integrality.
- Reduced norm.
- Reduced trace.
- Unit conditions.
- Projective equivalence.

The arithmetic group must be explicitly specified.

### 4.3 Projective group

The natural projective group is constructed from the multiplicative group of the quaternion algebra:

    B^*

modulo its central scalars.

Its local realization at a split prime is related to:

    PGL_2(Q_p)

The actual arithmetic subgroup depends on the selected order, localization and integrality conditions.

An arbitrary order and arbitrary subgroup must not be assumed to produce the desired lattice.

## 5. Classical LPS construction

The initial finite spectral reference is the classical Lubotzky-Phillips-Sarnak construction.

This section supersedes any incompatible parameter interpretation in earlier drafts of RAMANUJAN.md.

### 5.1 Quaternion algebra

The classical construction uses the Hamilton quaternion algebra over Q:

    B = (-1,-1)_Q

It is ramified at:

    {2, infinity}

and split at every odd prime.

Thus, for an odd tree prime p:

    B tensor_Q Q_p ~= M_2(Q_p)

This provides the local embedding into the Bruhat-Tits setting.

### 5.2 Tree prime

Choose an odd prime:

    p

For the classical explicit LPS family, impose:

    p ≡ 1 (mod 4)

The graph degree is:

    d = p + 1

The quaternion generators are selected from integral quaternions of reduced norm p.

In the Hamilton quaternion representation:

    alpha = a0 + a1*i + a2*j + a3*k

with:

    Nrd(alpha) =
      a0^2 + a1^2 + a2^2 + a3^2

The selected norm-p elements provide the p+1 elementary tree transitions, with the appropriate projective and inverse conventions.

The generator construction must verify:

    Nrd(alpha) = p

for every selected generator.

### 5.3 Congruence prime

Choose a separate odd prime:

    q

For the classical explicit construction:

    q ≠ p

and:

    q ≡ 1 (mod 4)

The Legendre symbol determines the relevant finite projective group.

If:

    (p/q) = -1

the generated finite group is:

    PGL_2(F_q)

and the resulting graph is bipartite.

If:

    (p/q) = 1

the generated finite group is:

    PSL_2(F_q)

and the resulting graph is non-bipartite.

The exact finite group must be verified from the selected generators.

### 5.4 Finite reduction

Choose:

    epsilon in F_q

such that:

    epsilon^2 = -1

For a selected quaternion:

    alpha = a0 + a1*i + a2*j + a3*k

the corresponding finite matrix is represented by:

    [ a0 + epsilon*a1    a2 + epsilon*a3  ]
    [ -a2 + epsilon*a3   a0 - epsilon*a1  ]

in PGL_2(F_q), subject to the selected coordinate convention.

This defines the generator reduction used by the explicit LPS construction.

The implementation must verify:

1. Matrix entries.
2. Nonzero determinant.
3. Projective equivalence.
4. Generator distinctness.
5. Generator inverses.
6. Generated subgroup.
7. Expected group identification.

Reduction must be performed at q.

The prime q is not the quaternion ramification prime in the classical Hamilton construction.

### 5.5 Arithmetic lattice

The selected quaternion norm-p elements generate an arithmetic group acting on:

    T_p

The local action is used to identify the tree with the Cayley graph of the corresponding free group under the appropriate hypotheses.

Congruence reduction produces a finite group and a finite Cayley graph.

The equivalence between the arithmetic quotient and the Cayley graph must be established through the specific group action and stabilizers.

It is not a consequence of sharing the same generating-set notation.

### 5.6 Ramanujan theorem

For the classical LPS construction, the resulting finite graphs are (p+1)-regular Ramanujan graphs.

The theorem is applicable under the construction's arithmetic and congruence hypotheses.

The nontrivial adjacency eigenvalues satisfy:

    |lambda| <= 2 * sqrt(p)

The trivial eigenvalues require special treatment.

For a connected non-bipartite graph:

    lambda = p + 1

is the trivial eigenvalue.

For a connected bipartite graph:

    lambda = p + 1
    lambda = -(p + 1)

are both trivial eigenvalues.

The implementation must not incorrectly reject a bipartite Ramanujan graph because of its negative trivial eigenvalue.

### 5.7 Quotient conventions

The finite Cayley graph and the tree quotient must be compared using the correct group action.

The research must establish:

- The acting arithmetic subgroup.
- Its congruence subgroup.
- The kernel of reduction.
- The finite image.
- The vertex stabilizers.
- The edge stabilizers.
- The orbit structure.
- The treatment of loops.
- The treatment of multiple edges.
- Bipartiteness.

A finite quotient of a tree need not automatically be a simple graph.

The explicit LPS Cayley construction must be distinguished from more general arithmetic quotient graphs.

## 6. Ramanujan spectral property

Let:

    X = (V,E)

be a finite connected d-regular graph.

Let:

    A_X

be its adjacency matrix.

The graph is Ramanujan if every nontrivial adjacency eigenvalue satisfies:

    |lambda| <= 2*sqrt(d-1)

For the Bruhat-Tits tree quotient:

    d = p + 1

and therefore:

    |lambda| <= 2*sqrt(p)

The spectral property is an arithmetic theorem, not an experimental observation.

Numerical eigenvalue calculations can verify small examples and detect implementation errors.

They cannot prove that an arbitrary family of graphs is Ramanujan.

The computational result must be labelled:

    SPECTRAL_CHECK_PASSED

The mathematical result must be labelled separately:

    RAMANUJAN_PROOF_ESTABLISHED

## 7. Cayley Torus Key Ring

### 7.1 Abstract derivation group

Define:

    A

as a finite abelian group written additively.

It satisfies:

    a + b = b + a

The group may be represented as a product of cyclic groups or through another explicitly established representation.

Its identity is:

    0_A

### 7.2 Cayley graph

Let:

    S subset A

be a generating set.

Define:

    Cay(A,S)

with vertices:

    V = A

and transitions:

    a -> a+s

The graph is connected precisely when S generates A.

The Cayley graph represents the algebraic group.

It is not automatically an algebraic torus or a Ramanujan graph.

### 7.3 Group action

Let:

    X

be a public-object domain.

Define:

    rho : A x X -> X

The action must satisfy:

    rho(0_A,x) = x

and:

    rho(a+b,x) = rho(a,rho(b,x))

The public representation is:

    E_r = rho(r,E_0)

The action must be mathematically specified.

The notation does not imply scalar multiplication or an isogeny unless the implementation establishes that correspondence.

### 7.4 Hierarchical composition

For:

    r_parent in A

and:

    delta_child in A

define:

    r_child = r_parent + delta_child

Then:

    E_child = rho(delta_child,E_parent)

This is an algebraic derivation relationship.

It does not independently authorize the child.

Authorization remains an operation of the separate authority system.

## 8. Isogeny-based realization

### 8.1 Quadratic field

The initial reference model uses:

    K_C = Q(sqrt(-s))

where s is a prime satisfying:

    s ≡ 3 (mod 4)

To avoid ambiguity with the LPS tree prime p, the CSIDH field prime is denoted s here.

The initial order is:

    O_C = Z[sqrt(-s)]

Its conductor is:

    f = 2

Its discriminant is:

    Delta_C = -4s

The maximal order has discriminant:

    -s

The two orders must not be conflated.

### 8.2 Class group

Define:

    A = Cl(O_C)

as the group of proper invertible fractional ideal classes.

The group operation is ideal multiplication.

It is finite and abelian.

Not every ideal of a nonmaximal order is invertible.

Only the proper invertible ideal classes participate in the defined class group.

### 8.3 Supersingular action domain

The reference CSIDH construction uses an appropriately defined set of supersingular elliptic curves over:

    F_s

with the required endomorphism order and Frobenius orientation.

A representative base curve is:

    E_0 : y^2 = x^3 + x

The relevant Frobenius endomorphism satisfies:

    pi^2 = [-s]

and the intended rational endomorphism order is:

    Z[pi] = Z[sqrt(-s)]

The action domain must retain the orientation and the field of definition.

It must not be replaced with an arbitrary set of supersingular j-invariants.

### 8.4 Class-group action

For a suitable ideal class:

    [a] in Cl(O_C)

define:

    [a] * E = E/E[a]

where:

    E[a] = intersection over alpha in a of ker(alpha)

The exact ideal-to-isogeny correspondence must be established.

For the specified reference construction, the class-group action is free and transitive on its properly defined action domain.

Consequently, that domain is a torsor under the class group.

After selecting a base curve, the action gives a correspondence between class-group elements and action-domain elements.

The action domain is not itself automatically a group.

### 8.5 Composition

For ideal classes:

    [a],[b] in Cl(O_C)

the action satisfies:

    ([a][b]) * E = [a] * ([b] * E)

Since the class group is abelian:

    [a][b] = [b][a]

The resulting action is commutative.

This supplies a concrete candidate realization of the abstract derivation group.

### 8.6 Exponent representation

For selected prime ideals:

    l_1,...,l_n

define:

    q : Z^n -> Cl(O_C)

by:

    q(e) = product([l_i]^e_i)

The relation lattice is:

    R = ker(q)

Therefore:

    Z^n/R ~= Cl(O_C)

only when the selected classes generate the entire class group.

A 74-coordinate CSIDH-style representation is not a 74-dimensional algebraic torus.

It is an exponent encoding.

The relation lattice and the generation property must be established to the extent required by the implementation.

### 8.7 Security distinction

The mathematical validity of a class-group action does not establish cryptographic security.

Security requires independent evaluation of:

- The group-action inverse problem.
- Classical attack complexity.
- Quantum attack complexity.
- Parameter-specific attacks.
- Key validation.
- Side-channel resistance.
- Implementation correctness.

No quantum-resistance claim follows merely from the use of supersingular curves.

## 9. Algebraic torus interpretation

The term Cayley Torus is retained as the architectural name.

A genuine algebraic torus must be separately defined.

Let:

    T

be an algebraic torus over a field K.

Its character lattice is:

    X*(T)

and its cocharacter lattice is:

    X_*(T)

The Galois action on these lattices is part of the torus definition.

The research must determine whether:

    T(K)

or a suitable finite subgroup of its rational points gives a group isomorphic to the proposed derivation group.

If such an isomorphism exists, establish it explicitly.

If no such construction is established, retain the finite abelian group as the derivation structure without claiming it is a torus.

A class group is not automatically the rational-point group of an algebraic torus.

An algebraic torus is not automatically an isogeny class group.

A Cayley graph is not automatically either.

## 10. Relationship between the arithmetic structures

This section defines the central research boundary.

### 10.1 LPS quaternion algebra

The LPS construction uses:

    B_LPS = (-1,-1)_Q

with ramification:

    {2,infinity}

Its local splitting at the tree prime provides:

    B_LPS tensor_Q Q_p ~= M_2(Q_p)

This enables the arithmetic action on the Bruhat-Tits tree.

### 10.2 CSIDH quadratic order

The initial isogeny construction uses:

    K_C = Q(sqrt(-s))

and:

    O_C = Z[sqrt(-s)]

Its class group acts on a suitable supersingular elliptic-curve domain.

### 10.3 No automatic identification

The following objects are distinct:

    B_LPS
    K_C
    O_C
    Cl(O_C)
    PGL_2(Q_p)
    T_p

There is no automatic isomorphism between:

    Cl(O_C)

and:

    PGL_2(F_q)

There is no automatic homomorphism between:

    Cl(O_C)

and the LPS arithmetic subgroup.

There is no automatic equivalence between:

    Cay(Cl(O_C),S_C)

and:

    Cay(H_LPS,S_LPS)

The fact that both constructions can be expressed using Cayley graphs does not establish an algebraic connection.

### 10.4 Possible future connections

Research may investigate:

- Common algebraic groups.
- Quaternionic embeddings of quadratic orders.
- Compatible local representations.
- Group homomorphisms.
- Equivariant maps.
- Correspondences between isogeny structures and arithmetic groups.
- Spectral properties of independently defined graphs.

Each proposed relationship requires a precise mathematical statement and proof.

No relationship should be added to the implementation merely to make the architecture appear unified.

## 11. Authority DAG

The authority structure is independent of the preceding arithmetic constructions.

Define:

    D = (V_D,E_D)

where:

- V_D contains authority identities.
- E_D contains directed delegation relationships.

Require:

    D is a directed acyclic graph.

The authority graph is not:

- The Bruhat-Tits tree.
- The LPS finite graph.
- The Cayley graph of the class group.
- The isogeny graph.

It has different semantics and different correctness requirements.

The authority kernel must enforce:

1. Authorized issuance.
2. Authorized delegation.
3. Acyclicity.
4. Epoch validity.
5. Signed revocation.
6. Capability verification.
7. Rejection of expired or revoked authority.

A successful algebraic derivation does not establish authorization.

## 12. Quantum-security boundary

The following implications are explicitly rejected:

    Ramanujan expansion
        does not imply
    quantum resistance

    Acyclic delegation
        does not imply
    quantum resistance

    Commutative group action
        does not imply
    quantum resistance

    Quaternion arithmetic
        does not imply
    quantum resistance

    Supersingular isogenies
        do not automatically imply
    quantum resistance

Security must be established for the actual cryptographic construction and its parameters.

The architecture may remain independent of the cryptographic substrate.

Its security properties cannot be transferred automatically between substrates.

## 13. Mathematical acceptance criteria

The consolidated foundation is accepted only when the following conditions are satisfied.

### Bruhat-Tits tree

1. Local field defined.
2. Lattice construction specified.
3. Adjacency relation established.
4. Tree degree established.
5. Group action defined.
6. Vertex stabilizer identified.

### LPS construction

1. Quaternion algebra specified.
2. Ramification verified.
3. Splitting at p established.
4. Arithmetic group specified.
5. Norm-p generators constructed.
6. Congruence reduction established.
7. Finite group identified.
8. Cayley representation established.
9. Tree quotient relationship established.
10. Ramanujan theorem hypotheses verified.

### Cayley Torus

1. Finite abelian group defined.
2. Group representation established.
3. Generating set justified.
4. Cayley graph constructed.
5. Public-object action defined.
6. Action axioms established.
7. Hierarchical composition verified.

### Isogeny realization

1. Quadratic field specified.
2. Order and discriminant established.
3. Class group defined.
4. Supersingular action domain specified.
5. Ideal-to-isogeny correspondence established.
6. Action theorem applicable.
7. Exponent representation justified.
8. Computational composition verified.

### Authority

1. Directed acyclic graph defined.
2. Issuance separated from derivation.
3. Delegation authorization defined.
4. Epoch handling defined.
5. Revocation verification defined.

### Cross-structure relationships

Every claimed map, homomorphism, action, isomorphism or equivalence must have its own mathematical justification.

An unproved relationship must remain an explicit research question.

## 14. Implementation principles

The mathematical utility must retain:

- Go 1.24 or newer.
- MIT license.
- Standard-library-first design.
- No mandatory third-party dependencies.
- No CGo.
- Deterministic mathematical primitives.
- Reproducible experiments.
- Independent testable modules.
- Unix-style composability.
- Separation between mathematics and authority.

The core must remain usable without a cryptographic provider, hosted service or external API.

Experimental implementations must not contaminate the mathematical foundation.

## 15. Canonical project structure

    isokey-math/
    |
    +-- cmd/
    |
    +-- internal/
    |   +-- bruhat_tits/
    |   +-- ramanujan/
    |   +-- cayley_torus/
    |   +-- isogeny/
    |   +-- hash_to_walk/
    |   +-- algebra/
    |   +-- verify/
    |
    +-- model/
    |
    +-- experiments/
    |
    +-- specification/
    |   +-- MATHEMATICAL_FOUNDATION.md
    |   +-- RAMANUJAN.md
    |   +-- CAYLEY_TORUS.md
    |   +-- ISOGENY_ACTION.md
    |
    +-- examples/
    |
    +-- testdata/
    |
    +-- Makefile
    +-- go.mod
    +-- README.md
    +-- LICENSE

This structure defines module boundaries, not permission to implement unproved operations.

The authority kernel remains a separate project.

## 16. Research conclusions

The consolidated mathematical foundation contains three independently meaningful constructions:

1. An infinite Bruhat-Tits tree with a local group action.
2. A finite arithmetic Ramanujan construction with a provable spectral property under its hypotheses.
3. A finite abelian class-group action on an appropriate supersingular elliptic-curve domain.

The Cayley Torus Key Ring is the proposed algebraic interface for key derivation.

The authority DAG is an independent directed acyclic authorization mechanism.

The LPS and CSIDH constructions are not yet proven to form one common algebraic structure.

That relationship remains open.

The architecture must preserve this independence.

## 17. Next stage

The next stage is mathematical computation.

The implementation must begin with the smallest primitives that can be independently verified:

1. Prime arithmetic.
2. Finite-field arithmetic.
3. Quaternion arithmetic.
4. Quadratic-order arithmetic.
5. Ideal-class representations.
6. Finite group operations.
7. Cayley graph construction.
8. Adjacency matrices.
9. Spectral verification.

Each primitive must have explicit mathematical invariants and tests.

No production cryptographic operation is introduced at this stage.

The governing development sequence remains:

    Define
      |
    Prove
      |
    Compute
      |
    Verify
      |
    Implement
      |
    Integrate

Mathematical correctness takes precedence over implementation convenience.
