# Bruhat–Tits Foundation

**Project:** isokey-math  
**Specification:** 0.1.0  
**Status:** Initial construction

## 1. Objective

Define the Bruhat–Tits tree used as the geometric foundation of Isokey's initial mathematical construction.

The initial group is:

\[
G=PGL_2(\mathbb Q_p)
\]

where \(p\) is a prime.

The construction remains parameterised by \(p\). No particular prime is selected at this stage.

## 2. Local field

Let:

\[
F=\mathbb Q_p
\]

with:

- Ring of integers: \(\mathbb Z_p\).
- Maximal ideal: \(p\mathbb Z_p\).
- Residue field: \(\mathbb F_p\).
- Valuation: \(v_p\).
- Uniformizer: \(p\).

The residue field has cardinality:

\[
q=p
\]

## 3. Vertices

Let \(V\) be the set of homothety classes of rank-two \(\mathbb Z_p\)-lattices in \(\mathbb Q_p^2\).

A lattice is a free \(\mathbb Z_p\)-submodule:

\[
L\subset\mathbb Q_p^2
\]

of rank two that spans \(\mathbb Q_p^2\).

Two lattices \(L_1,L_2\) represent the same vertex if:

\[
L_1=aL_2
\]

for some:

\[
a\in\mathbb Q_p^\times
\]

Write the vertex represented by \(L\) as \([L]\).

## 4. Edges

Two distinct vertices \([L_1]\) and \([L_2]\) are adjacent if representatives can be chosen such that:

\[
pL_1\subsetneq L_2\subsetneq L_1
\]

and:

\[
[L_1:L_2]=p
\]

This relation is symmetric on homothety classes.

The resulting graph is the Bruhat–Tits tree of \(PGL_2(\mathbb Q_p)\).

## 5. Structural properties

The tree is:

- Connected.
- Infinite.
- Acyclic.
- Locally finite.
- \((p+1)\)-regular.

Every vertex has exactly:

\[
p+1
\]

neighbours.

The tree is not a finite graph. Any finite computational representation must explicitly identify itself as a truncation or finite quotient.

## 6. Group action

The group:

\[
PGL_2(\mathbb Q_p)
=
GL_2(\mathbb Q_p)/\mathbb Q_p^\times
\]

acts on vertices through its action on lattices.

For a representative matrix \(g\):

\[
g:[L]\mapsto[gL]
\]

This action preserves adjacency.

The stabilizer of a vertex is conjugate to the image of \(GL_2(\mathbb Z_p)\) in \(PGL_2(\mathbb Q_p)\).

## 7. Finite computational representation

The initial implementation must support finite-radius exploration around a selected root vertex.

A radius-\(r\) exploration is not the complete tree.

For a root vertex in a \((p+1)\)-regular tree, the number of vertices at distance \(n\geq1\) is:

\[
(p+1)p^{n-1}
\]

The number of vertices within radius \(r\) is:

\[
1+(p+1)\frac{p^r-1}{p-1}
\]

for \(r\geq0\).

These counts provide an initial computational invariant.

## 8. Arithmetic quotient research

The next stage investigates arithmetic subgroups:

\[
\Gamma\subset PGL_2(\mathbb Q_p)
\]

and their actions on the tree.

A quotient must be defined through an actual group action:

\[
\Gamma\backslash T
\]

The research must establish:

- The construction of \(\Gamma\).
- Discreteness.
- The relevant stabilizers.
- Whether the action is free or has nontrivial vertex stabilizers.
- Quotient finiteness.
- Quotient connectivity.
- Quotient regularity.
- Any required edge multiplicity or orientation conventions.

A quotient is not automatically a simple graph. Loops, multiple edges and stabilizers must be handled explicitly.

## 9. Ramanujan research

The arithmetic quotient is a candidate for the Ramanujan construction.

The Ramanujan property must follow from the applicable arithmetic construction and theorem.

It must not be inferred merely from:

- Regularity.
- Connectivity.
- Expansion.
- Numerical spectral observations.

The spectral analysis must distinguish trivial eigenvalues from nontrivial eigenvalues, including the bipartite case.

## 10. Implementation boundaries

The initial Go implementation may provide:

1. Prime parameter validation.
2. Finite-radius tree exploration.
3. Vertex and edge representations.
4. Adjacency verification.
5. Degree verification.
6. Vertex-count verification.
7. Deterministic serialization.

It must not claim to implement arithmetic quotients until the arithmetic group construction has been specified.

## 11. Acceptance criteria

The module is accepted when:

- The mathematical definitions are represented consistently.
- Finite-radius exploration matches the theoretical vertex counts.
- Every generated vertex has the expected degree, accounting for the exploration boundary.
- Every generated edge satisfies the lattice adjacency definition.
- The generated finite-radius structure contains no cycles.
- Tests cover multiple valid primes and radii.

Computational tests verify finite representations. They do not replace the mathematical proof of the infinite tree's properties.
