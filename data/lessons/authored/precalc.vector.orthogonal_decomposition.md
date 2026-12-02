# Decomposing a vector into orthogonal components

Any vector can be split into a component parallel to a chosen direction and a component perpendicular to it. The two pieces add back to the original vector.

## The parallel component

The projection of v onto u is the scalar k u, where k is the dot product of v and u divided by the squared length of u. This component lies along u. Its length is the absolute value of k times the length of u.

## The perpendicular component

Subtract the parallel component from v to get the perpendicular component. The dot product of the perpendicular component with u is zero. That zero is the check that the split is orthogonal.

## Checking the decomposition

Add the two components and recover v. Then dot the perpendicular component with u. A nonzero dot product means the decomposition has an arithmetic error.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

## Theorem (projection and perpendicular part)

For $\mathbf b\neq\mathbf 0$,
$$\mathbf a=\operatorname{proj}_{\mathbf b}\mathbf a+\bigl(\mathbf a-\operatorname{proj}_{\mathbf b}\mathbf a\bigr),\qquad \operatorname{proj}_{\mathbf b}\mathbf a=\frac{\mathbf a\cdot\mathbf b}{\mathbf b\cdot\mathbf b}\,\mathbf b,$$
and the second summand is orthogonal to $\mathbf b$.

## Proof

The projection is a multiple $c\mathbf b$ chosen so the remainder is orthogonal: $(\mathbf a-c\mathbf b)\cdot\mathbf b=0$ gives $c=(\mathbf a\cdot\mathbf b)/(\mathbf b\cdot\mathbf b)$. The decomposition is then an identity.

## Worked example

Take $\mathbf a=(3,4)$ and $\mathbf b=(1,0)$.

**Step 1.** Dot: $\mathbf a\cdot\mathbf b=3$ and $\mathbf b\cdot\mathbf b=1$.

**Step 2.** Projection: $3(1,0)=(3,0)$.

**Step 3.** Remainder: $(3,4)-(3,0)=(0,4)$.

**Answer.** $\operatorname{proj}_{\mathbf b}\mathbf a=(3,0)$ and the perpendicular part is $(0,4)$.

**Check.** $(0,4)\cdot(1,0)=0$, and the two pieces add back to $(3,4)$.

### Common mistake

Dividing by $|\mathbf b|$ instead of $\mathbf b\cdot\mathbf b$ gives $3(1,0)/1$ here only by accident; for $\mathbf b=(2,0)$ it would double the answer.
