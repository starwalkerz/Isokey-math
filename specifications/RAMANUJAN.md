# Arithmetic Ramanujan Quotients

**Project:** isokey-math  
**Specification:** 0.1.0  
**Status:** Research construction

## 1. Objective

Investigate finite arithmetic quotients of the Bruhat–Tits tree associated with:

\[
G=PGL_2(\mathbb Q_p)
\]

The objective is to identify an arithmetic construction that provides finite regular graphs with a provable Ramanujan spectral property.

The initial reference construction is the arithmetic framework underlying the Lubotzky–Phillips–Sarnak (LPS) Ramanujan graphs.

This is a research specification, not a claim that the Isokey quotient has already been constructed.

## 2. Prime parameters

Introduce two distinct primes:

\[
p\neq \ell
\]

Their roles are different:

- \(p\) determines the local field and the degree of the Bruhat–Tits tree.
- \(\ell\) is the finite ramification prime of the quaternion algebra.

The initial candidate construction uses:

\[
B/\mathbb Q
\]

a quaternion algebra ramified at:

\[
\{\infty,\ell\}
\]

Consequently:

- \(B\) is a division algebra over \(\mathbb Q\).
- \(B\) is split over \(\mathbb Q_p\), since \(p\neq\ell\).
- There is a local identification:

\[
B\otimes_{\mathbb Q}\mathbb Q_p
\simeq M_2(\mathbb Q_p)
\]

This provides the connection to the Bruhat–Tits tree of \(PGL_2(\mathbb Q_p)\).

## 3. Arithmetic order

Let:

\[
\mathcal O\subset B
\]

be an order, initially investigating maximal orders.

Define the reduced norm:

\[
\operatorname{Nrd}:B\rightarrow\mathbb Q
\]

and the reduced trace:

\[
\operatorname{Trd}:B\rightarrow\mathbb Q
\]

The relevant arithmetic group is constructed from elements of \(\mathcal O\) satisfying norm and integrality conditions.

The exact group, its centre, and the projective quotient must be fixed before graph construction.

## 4. Local embedding

Using the splitting at \(p\), embed the relevant arithmetic group into:

\[
PGL_2(\mathbb Q_p)
\]

This gives an action on the Bruhat–Tits tree:

\[
T_p
\]

The construction must explicitly distinguish:

- The global quaternion algebra.
- Its arithmetic order.
- Its global arithmetic group.
- Its local image.
- Its action on the tree.

These are related objects, not interchangeable representations.

## 5. Candidate finite quotients

Investigate reduction at the ramification prime \(\ell\), where the quaternion algebra has a division-algebra local structure.

The appropriate finite quotient group and reduction map must be established from the chosen order and arithmetic subgroup.

The resulting finite graph may be represented through a Cayley graph or a related coset graph, provided the equivalence with the tree quotient is established.

The specification must determine:

1. The finite group.
2. The reduction homomorphism.
3. Its kernel.
4. The quotient subgroup.
5. The generating set.
6. The relationship between generators and tree neighbours.
7. Connectivity.
8. Vertex and edge stabilizers.
9. Loops and multiple-edge conventions.

A Cayley graph representation is not, by itself, proof that the graph is the desired arithmetic quotient.

## 6. Ramanujan property

For a finite connected \(d\)-regular graph, the Ramanujan condition bounds its nontrivial adjacency eigenvalues:

\[
|\lambda|\leq 2\sqrt{d-1}
\]

For the initial tree:

\[
d=p+1
\]

and therefore:

\[
|\lambda|\leq 2\sqrt p
\]

The treatment of trivial eigenvalues must account for bipartite graphs, where \(-d\) is also a trivial eigenvalue.

The Ramanujan property must be established through the applicable arithmetic theorem and its hypotheses.

Numerical eigenvalue calculations are supporting computational checks only.

## 7. Arithmetic hypotheses

The research must establish the exact conditions on \(p\), \(\ell\), the quaternion algebra, and the chosen order.

In particular, investigate the congruence and splitting conditions required by the selected LPS construction.

Do not assume that choosing any two distinct primes produces an LPS graph.

Do not assume that every arithmetic quotient of a Bruhat–Tits tree is Ramanujan.

The final construction must cite and verify the hypotheses of the theorem being used.

## 8. Computational verification

The computational module should eventually support:

- Prime parameter validation.
- Quaternion algebra parameter inspection.
- Order and norm calculations for explicitly represented examples.
- Finite group construction.
- Generator verification.
- Cayley graph construction.
- Degree verification.
- Connectivity testing.
- Adjacency matrix construction.
- Numerical spectrum calculation.
- Ramanujan-bound comparison.

Each numerical result must report its parameters and precision.

A numerical pass must be labelled:

`SPECTRAL_CHECK_PASSED`

It must not be labelled:

`RAMANUJAN_PROOF_ESTABLISHED`

## 9. Relationship to Isokey

The arithmetic quotient is a mathematical component of the proposed key construction.

It is not the authority graph.

The authority graph remains a separate directed acyclic graph governing issuance and delegation.

No security property of the authority DAG follows automatically from the Ramanujan property.

Likewise, spectral expansion does not establish cryptographic security against quantum adversaries.

## 10. Acceptance criteria

The arithmetic construction is accepted only when:

1. The quaternion algebra is explicitly specified.
2. Its ramification set is verified.
3. Its splitting at \(p\) is established.
4. The arithmetic order is specified.
5. The acting group is defined without ambiguity.
6. The reduction map is established.
7. The finite quotient is constructed.
8. The graph generators are mathematically justified.
9. The quotient's graph properties are established.
10. The applicable Ramanujan theorem is identified and its hypotheses verified.

Until these conditions are met, the construction remains a candidate research model.
