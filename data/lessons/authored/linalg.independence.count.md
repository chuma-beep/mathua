# Linear independence

## Independent or dependent

A set of vectors is linearly independent when no one of them can be written as a combination of the others. Two vectors in the plane are independent exactly when they do not lie along the same line, and three vectors in space are independent exactly when they do not lie in the same plane.

Dependence means the set contains a redundancy: one vector adds no direction that the others did not already provide.

## Counting the independent ones

The number of independent vectors in a set is the dimension of what they span, and it is the rank of the matrix formed by putting them as rows. Three vectors with a rank of two contain two independent directions and one that is a combination of them.

The count is what matters rather than which ones, since any maximal independent subset spans the same space.

## Why the count is the dimension

A space has a dimension when every independent set inside it has at most the same size, and every spanning set has at least that size. The independent sets that reach the maximum are the bases, and they all have the same number of vectors.

That equality is what makes dimension well defined, and it is the reason a basis is a choice rather than a property of the space.

## Theorem (counting independent vectors)

Any set of more than $n$ vectors in $\mathbb R^n$ is linearly dependent, and $n$ vectors are independent exactly when the matrix with them as columns has rank $n$.

## Proof

Independence of $v_1,\dots,v_k$ means the only solution of $c_1v_1+\cdots+c_kv_k=0$ is $c=0$, which is the statement that the null space of the $n\times k$ matrix $A=[v_1\,\cdots\,v_k]$ is trivial. By rank–nullity, $\mathrm{rank}(A)+\mathrm{nullity}(A)=k$, so the null space is trivial iff $\mathrm{rank}(A)=k$; but $\mathrm{rank}(A)\le n$, so $k>n$ is impossible.

## Worked example

Test $(1,2)$ and $(2,4)$ in $\mathbb R^2$.

**Step 1.** Solve $c_1(1,2)+c_2(2,4)=(0,0)$: the equations are $c_1+2c_2=0$ and $2c_1+4c_2=0$, the second twice the first.

**Step 2.** The system has the nonzero solution $c=(-2,1)$.

**Step 3.** The matrix has rank $1<2$.

**Answer.** The pair is dependent, since $(2,4)=2(1,2)$.

**Check.** Three vectors in $\mathbb R^2$, for instance $(1,0),(0,1),(1,1)$, must be dependent: indeed $(1,1)=(1,0)+(0,1)$.

### Common mistake

Judging independence by counting vectors alone. $n$ vectors in $\mathbb R^n$ can still be dependent, as the worked pair shows.
