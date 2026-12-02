# Linking numbers

The linking number measures how two components of a link wind around each other. It is half the signed sum of the crossings between the two components.

## The crossing sum

For a two-component link, the linking number is half the signed sum of mixed crossings. Only crossings between the two components are counted.

## The Hopf link

The Hopf link has two mixed crossings of the same sign. Its linking number is one.

## The unlink

Two separated circles have no mixed crossings. Their linking number is zero, and any link with linking number zero may still be nontrivial.

To check your understanding, sum the mixed crossings, count the mixed crossings and count the mixed crossings.

Linking number is the simplest invariant of a two-component link.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** The linking number of two oriented disjoint knots $J, K$ is symmetric, invariant under
ambient isotopy, and vanishes whenever $J$ bounds an oriented surface disjoint from $K$. Equivalently,
for a Seifert surface $\Sigma$ of $K$ with Seifert matrix $V$ and homology classes $j = [J]$,
$\operatorname{lk}(J,K) = j^{\mathsf T} V k$ for suitable $k$.

## Proof

*Invariance.* Reidemeister II and III preserve the signed sum of mixed crossings by the same
cancellation argument as for the writhe, and Reidemeister I only creates crossings of a single
component, which are not mixed and so do not enter the sum.

*Vanishing.* Suppose $J$ bounds an oriented surface $S$ with $S \cap K = \varnothing$. Push $J$ off
itself along $S$; the pushoff $J'$ is disjoint from $J$ and from $K$. The linking number equals the
intersection number of $J'$ with any surface spanning $K$, and $J'$ can be chosen to miss that
surface as well, so the intersection number is $0$. $\blacksquare$

## Worked example

Compute the linking numbers in the Hopf link and the Whitehead link.

**Step 1.** Hopf link: two crossings, both mixed, both of the same sign. So
$\operatorname{lk} = \tfrac12(1+1) = 1$.

**Step 2.** Whitehead link: read the diagram and total the mixed crossings. Its two crossings have
opposite signs, giving $\operatorname{lk} = \tfrac12(1 - 1) = 0$.

**Step 3.** Check the Whitehead link geometrically: one component bounds a disc that the other passes
through twice in opposite directions, so the algebraic intersection is zero.

**Answer.** $\operatorname{lk}(\text{Hopf}) = \pm 1$ (sign by orientation) and
$\operatorname{lk}(\text{Whitehead}) = 0$.

**Check.** Splitting a link forces $\operatorname{lk} = 0$, since separated components have no mixed
crossings at all; the Whitehead link shows the converse fails.

### Counterexample

The Borromean rings have pairwise linking numbers all zero,
$\operatorname{lk}(R_1,R_2) = \operatorname{lk}(R_2,R_3) = \operatorname{lk}(R_3,R_1) = 0$, yet the
three-component link is not split: cutting any one component frees the other two, but no component
can be separated from the rest. Pairwise linking numbers therefore do not detect entanglement with
more than two components.
