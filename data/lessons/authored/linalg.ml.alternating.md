# Alternating multilinear forms

An alternating multilinear form changes sign when two arguments are swapped. Such forms are the dual objects to multivectors.

## Dimension

The space of alternating k-forms on an n-dimensional space has dimension C(n,k). A basis is dual to the k-element subsets used for multivectors.

## Sign

Swapping two arguments multiplies the form by minus one. Any repeated argument therefore forces the value to be zero.

## Top form

The space of alternating n-forms is one-dimensional. The determinant is its normalised generator, and it vanishes on dependent arguments.

To check your understanding, count k-subsets, swap two arguments and identify the determinant.

Alternating forms are determinants in disguise, one argument at a time.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (alternating forms are determined on a basis)

An alternating $k$-form satisfies $\omega(\dots,v_i,\dots,v_j,\dots)=-\omega(\dots,v_j,\dots,v_i,\dots)$ and vanishes whenever two arguments coincide. On an $n$-dimensional space, alternating $k$-forms form a space of dimension $\binom nk$, with basis $e^{i_1}\wedge\cdots\wedge e^{i_k}$ over increasing multi-indices.

## Proof

Swapping two arguments permutes the arguments by an odd permutation, which flips the sign; taking $v_i=v_j$ makes the value equal to its own negative, hence zero. Any $\omega$ is determined by its values on basis vectors, and those vanish unless the indices are distinct; the value on a repeated index is zero and the value on any ordering is a sign times the value on the sorted ordering. Hence the sorted-index values give coordinates and there are exactly $\binom nk$ of them.

## Worked example

In $\mathbb R^3$ take $\omega=dx\wedge dy$ and evaluate on $(e_1,e_2)$, $(e_2,e_1)$, $(e_1,e_1)$.

**Step 1.** $dx\wedge dy(e_1,e_2)=1\cdot1-0\cdot0=1$.

**Step 2.** $dx\wedge dy(e_2,e_1)=0\cdot0-1\cdot1=-1$.

**Step 3.** $dx\wedge dy(e_1,e_1)=1\cdot0-0\cdot1=0$.

**Answer.** $+1$, $-1$, $0$, matching alternation and vanishing.

**Check.** $\binom32=3$ basis forms in degree 2 in $\mathbb R^3$: $dx\wedge dy$, $dx\wedge dz$, $dy\wedge dz$.

### Common mistake

Allowing a nonzero value on repeated arguments, which contradicts alternation and would make determinants fail.
