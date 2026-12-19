
# Isogeny Action

**Project:** isokey-math  
**Specification:** 0.1.0  
**Status:** Research construction

## 1. Objective

Define and verify the isogeny-based realization of the abstract commutative group action specified in CAYLEY_TORUS.md.

The initial reference model is CSIDH.

The objective is to establish:

1. The underlying imaginary quadratic order.
2. Its discriminant and conductor.
3. Its invertible ideal class group.
4. The supersingular elliptic-curve action domain.
5. The correspondence between ideal classes and isogenies.
6. The computational representation of ideal classes.
7. The composition and commutativity properties.
8. The conditions required for a valid implementation.

CSIDH is a mathematical reference construction. Its historical security estimates are not production security guarantees.

The isogeny implementation must remain independent of the authority kernel and must not redefine the authority graph.

## 2. Prime parameters

Let:

    p

be an odd prime satisfying:

    p >= 5
    p ≡ 3 (mod 4)

Let:

    ell_1, ell_2, ..., ell_n

be distinct odd primes satisfying:

    p + 1 = 4 * ell_1 * ell_2 * ... * ell_n

Equivalently:

    p = 4 * product(ell_i) - 1

The ell_i are the small isogeny degrees used in the initial CSIDH-style realization.

These conditions are construction-specific.

They must not be generalized to arbitrary primes or arbitrary collections of isogeny degrees.

The parameter validator must verify primality and all divisibility conditions.

## 3. Imaginary quadratic field

Define:

    K = Q(sqrt(-p))

Let:

    pi = sqrt(-p)

Then:

    pi^2 = -p

Since p ≡ 3 (mod 4), the maximal order of K is:

    O_K = Z[(1 + sqrt(-p))/2]

The initial CSIDH reference order is:

    O = Z[pi]
      = Z[sqrt(-p)]

This is not the maximal order.

Its conductor is:

    f = 2

Its discriminant is:

    Delta_O = -4p

The field discriminant is:

    Delta_K = -p

The relationship is:

    Delta_O = f^2 * Delta_K

The distinction between the maximal order and the CSIDH order must be preserved in every calculation.

The implementation must not silently replace O with O_K.

## 4. Ideal class group

Define:

    Cl(O)

as the group of proper invertible fractional O-ideals modulo principal fractional ideals.

The group operation is ideal multiplication.

For ideal classes:

    [a], [b] in Cl(O)

we have:

    [a] * [b] = [ab]

The identity is:

    [O]

The inverse is:

    [a]^-1

The group is finite and abelian.

Thus:

    [a] * [b] = [b] * [a]

The implementation must distinguish:

- Integral ideals.
- Fractional ideals.
- Proper ideals.
- Invertible ideals.
- Principal ideals.
- Ideal equivalence classes.

Not every ideal of a nonmaximal order is invertible.

Only the appropriate invertible ideals participate in the class group.

## 5. Supersingular elliptic curves

Define the base field:

    F_p

The initial curve is:

    E_0 : y^2 = x^3 + x

over F_p.

For the specified prime conditions, this curve is supersingular.

Its Frobenius endomorphism is:

    pi : E_0 -> E_0

with:

    pi^2 = [-p]

The F_p-rational endomorphism ring is:

    End_Fp(E_0) = Z[pi] = O

This equality is a required property of the reference construction.

It must not be inferred solely from the curve equation.

For another curve E in the action domain, the corresponding rational endomorphism ring must also be identified correctly.

## 6. Action domain

Define:

    X = E_l_p(O, pi)

This denotes the set of F_p-isomorphism classes of supersingular elliptic curves equipped with the required O-action, where the embedding:

    O -> End_Fp(E)

identifies pi with the p-power Frobenius.

The embedding is part of the mathematical structure.

It must not be discarded by treating the domain as an arbitrary collection of supersingular j-invariants.

The action domain must retain:

- The base field.
- The supersingular condition.
- The rational endomorphism order.
- The Frobenius identification.
- The F_p-isomorphism convention.

Two curves with the same geometric j-invariant are not automatically interchangeable as F_p-isomorphism classes with the required endomorphism structure.

## 7. Ideal-to-isogeny correspondence

Let:

    a

be an appropriate integral invertible O-ideal.

For an elliptic curve E in the action domain, define:

    E[a] = intersection over alpha in a of ker(alpha)

This is the subgroup annihilated by every element of the ideal.

It determines an isogeny:

    phi_a : E -> E/E[a]

The codomain is understood up to the required F_p-isomorphism.

Write:

    E/a = E/E[a]

The ideal-class action is:

    [a] * E = E/a

For an appropriate ideal representative, the degree is:

    deg(phi_a) = N(a)

where N(a) is the ideal norm.

The isogeny must be separable under the applicable prime-to-characteristic conditions.

The implementation must establish the exact conditions under which the ideal, kernel and isogeny are defined.

## 8. Group action theorem

The reference construction relies on the class-group action theorem.

For the correctly defined action domain:

    Cl(O) x X -> X

    ([a], E) -> [a] * E

the action is free and transitive under the theorem's hypotheses.

### 8.1 Freeness

If:

    [a] * E = E

then:

    [a] = [O]

### 8.2 Transitivity

For every:

    E_1, E_2 in X

there exists an ideal class:

    [a] in Cl(O)

such that:

    [a] * E_1 = E_2

### 8.3 Consequence

The action domain X is a torsor under Cl(O).

This means that after choosing a base curve E_0, every element of X corresponds to exactly one class-group element.

The correspondence depends on the chosen base curve.

The class group acts on the domain; the domain is not itself automatically a group.

This distinction is fundamental to the Cayley Torus Key Ring specification.

## 9. Composition convention

The implementation must fix one composition convention.

Using:

    [a] * E = E/a

ideal multiplication corresponds to composition of the associated isogenies, with the appropriate source and target curves.

For two classes:

    [a], [b] in Cl(O)

the resulting action satisfies:

    ([a] * [b]) * E
      = [ab] * E

Since the class group is abelian:

    [ab] = [ba]

Therefore:

    [a] * ([b] * E)
      = [b] * ([a] * E)

The implementation must verify this at the level of resulting F_p-isomorphism classes.

Equality of raw curve coefficients must not be confused with equality of isomorphism classes unless the selected curve representation guarantees canonical representatives.

## 10. Small-prime generators

For every selected small prime:

    ell_i

the construction uses:

    p ≡ -1 (mod ell_i)

Consequently:

    pi^2 = -p ≡ 1 (mod ell_i)

The prime ell_i splits in O:

    ell_i O = l_i * conjugate(l_i)

where:

    l_i = (ell_i, pi - 1)

and:

    conjugate(l_i) = (ell_i, pi + 1)

These are the relevant prime ideals of norm ell_i.

Their ideal classes provide elementary operations for evaluating the group action.

The inverse relationship is:

    [conjugate(l_i)] = [l_i]^-1

The exact ideal multiplication and conjugation conventions must be checked computationally.

## 11. Isogeny evaluation

For each selected ell_i, the implementation must compute the corresponding degree-ell_i isogeny.

The positive and negative exponent directions correspond to the two conjugate prime ideals.

For the positive direction, the relevant kernel is generated by an F_p-rational point of order ell_i.

For the negative direction, the relevant kernel belongs to the Frobenius eigenspace with eigenvalue -1, initially represented over F_(p^2).

The reference CSIDH construction exploits the Frobenius structure to make these operations efficient.

The implementation may investigate:

- Vélu's isogeny formulas.
- Montgomery curve representations.
- Kernel-point computation.
- Frobenius eigenspace selection.
- Repeated isogeny evaluation.
- Dual isogeny verification.

The mathematical definition must remain independent of the particular optimized evaluation algorithm.

An optimization is accepted only when it computes the same mathematical action.

## 12. Montgomery representation

For computational purposes, investigate the Montgomery model:

    E_A : y^2 = x^3 + A*x^2 + x

over F_p.

The model is nonsingular when:

    A^2 != 4

The coefficient A is useful as a compact representation of the curve.

However, a curve coefficient is not automatically a complete representation of an oriented curve or an ideal class.

The implementation must establish:

1. Validity of the curve.
2. Supersingularity.
3. Membership in the intended action domain.
4. Correct F_p-isomorphism conventions.
5. Correct correspondence with the abstract action.

For the specific CSIDH parameter conditions, the published construction provides a unique Montgomery coefficient for each relevant F_p-isomorphism class.

That result must be used only under its stated hypotheses.

## 13. Exponent-vector representation

The computational representation of an ideal class may use:

    e = (e_1, e_2, ..., e_n)

corresponding to:

    a(e) = product(l_i ^ e_i)

and:

    [a(e)] = product([l_i] ^ e_i)

where the exponent vector is an encoding of an ideal-class element.

Define the homomorphism:

    q : Z^n -> Cl(O)

by:

    q(e) = product([l_i] ^ e_i)

Its kernel is the relation lattice:

    R = ker(q)

Therefore:

    Cl(O) generated by the selected [l_i]
        is isomorphic to
    Z^n / R

provided the selected classes generate the entire class group.

This generation condition must be established, not assumed.

An exponent vector is not automatically a unique representation.

Two vectors e and e' represent the same class precisely when:

    e - e' belongs to R

The implementation must distinguish:

- A generating set.
- An exponent encoding.
- A canonical representative.
- The relation lattice.
- The full class group.

These are not interchangeable concepts.

## 14. CSIDH-512 reference parameters

The historical CSIDH-512 reference construction uses:

    n = 74

with a specific selection of small odd primes and:

    p = 4 * product(ell_i) - 1

The original parameterization uses bounded exponent vectors:

    e_i in [-5,5]

This produces a computational key representation with 74 coordinates.

It does not establish a 74-dimensional algebraic torus.

It does not prove that the coordinates are independent.

It does not establish that every bounded vector represents a distinct class.

The original construction uses heuristic arguments concerning the distribution of small ideal classes for efficient sampling.

Accordingly, these parameters are a historical research reference, not a production security recommendation or a universal parameter set.

The exact prime list, prime p, discriminant, and exponent bounds must be stored as explicit experimental parameters rather than reconstructed from undocumented assumptions.

## 15. Class-group verification

The mathematical utility must eventually support:

1. Construction of the quadratic order.
2. Discriminant verification.
3. Conductor verification.
4. Prime splitting verification.
5. Ideal norm calculation.
6. Ideal multiplication.
7. Ideal inversion.
8. Principal ideal detection.
9. Ideal equivalence.
10. Class-group relation verification.
11. Generator verification.
12. Relation-lattice computation where feasible.

The group order must not be guessed from the number of exponent vectors.

Where the full class group cannot be computed, the limitation must be recorded explicitly.

A successful evaluation of a collection of ideal classes is not proof that those classes generate the entire class group.

## 16. Action verification

The following properties must be tested.

### Identity

    [O] * E = E

### Composition

    ([a][b]) * E = [a] * ([b] * E)

### Commutativity

    [a] * ([b] * E)
      = [b] * ([a] * E)

### Inverse

    [a] * ([a]^-1 * E) = E

### Norm

For an appropriate integral ideal:

    degree(phi_a) = N(a)

### Codomain

The resulting curve must remain in the specified action domain.

The implementation must distinguish mathematical equality from equality of serialized representations.

## 17. Security boundary

The mathematical validity of the class-group action does not establish cryptographic security.

The research must separately investigate:

- The group-action inverse problem.
- The relevant isogeny-finding problems.
- Classical attack complexity.
- Quantum attack complexity.
- Parameter-specific attacks.
- Public-key validation.
- Side-channel exposure.
- Implementation correctness.
- Secret representation leakage.

No claim of quantum resistance may be derived merely from the use of supersingular elliptic curves or the commutativity of the class group.

CSIDH's original security estimates were conjectural and parameter-dependent.

The implementation must not label a research parameter set production-secure without a separate contemporary cryptographic assessment.

## 18. Relationship to the Cayley Torus Key Ring

The abstract derivation group is:

    A = Cl(O)

for the initial CSIDH realization.

The action domain is:

    X = E_l_p(O, pi)

The action is:

    A x X -> X

The Cayley graph can be constructed from selected ideal-class generators.

The resulting graph represents transitions under the class-group action.

It is not automatically:

- An algebraic torus.
- A Bruhat-Tits quotient.
- An LPS Ramanujan graph.
- A cryptographic authority graph.

Any connection to the Bruhat-Tits tree or arithmetic Ramanujan quotient requires an independent proof.

The class-group action provides the initial concrete realization of the abstract key derivation mechanism.

The authority DAG remains separate.

## 19. Implementation boundaries

The initial implementation must use:

- Go 1.24 or newer.
- MIT licensing.
- Standard-library-first design.
- No CGo.
- No mandatory external dependencies.
- Deterministic mathematical primitives.
- A standalone library and command-line utility.

The mathematical specification must not depend on Go-specific implementation details.

The implementation should follow the established repository structure:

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
    |
    +-- examples/
    |
    +-- testdata/
    |
    +-- Makefile
    +-- go.mod
    +-- README.md
    +-- LICENSE

The mathematics and implementation must remain separate.

The core must not import optional experimental libraries.

No authority implementation belongs in this repository.

## 20. Acceptance criteria

The isogeny construction is accepted only when:

1. The quadratic field is specified.
2. The order and conductor are established.
3. The discriminant is verified.
4. The class group is correctly defined.
5. The curve and Frobenius are specified.
6. The action domain is defined.
7. The ideal-to-isogeny correspondence is established.
8. The free and transitive action theorem is applicable.
9. The prime ideal generators are verified.
10. The exponent representation is justified.
11. The relation lattice is understood to the extent required by the implementation.
12. Isogeny evaluation is mathematically verified.
13. Composition and commutativity pass computational checks.
14. The security assumptions are separately documented.

Until these conditions are met, the construction remains a research specification.

## 21. Next research stage

The next document is:

    specification/MATHEMATICAL_FOUNDATION.md

It must consolidate the three independently specified mathematical structures:

1. The Bruhat-Tits tree and its arithmetic setting.
2. The finite arithmetic Ramanujan construction.
3. The class-group action and Cayley Torus Key Ring.

Its purpose is to establish exactly which maps, homomorphisms, actions and equivalences exist between them.

No relationship may be assumed merely because the structures share a group-theoretic representation.

Only after that mathematical foundation is consistent should the computational primitives be implemented.
