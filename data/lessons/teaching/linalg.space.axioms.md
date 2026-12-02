# Vector Spaces and Their Axioms

**Vector space:** A set $V$ over a field $F$ with an addition and a scalar multiplication, satisfying closure, associativity, commutativity, an additive identity, additive inverses, and the compatibility and distributivity laws. The axioms are what every proof in linear algebra is allowed to use.

## One set, two operations, eight rules

Addition makes $V$ an abelian group: it is closed, associative and commutative, has a zero vector, and every vector has a negative. Scalar multiplication adds the field action: $1v = v$, $(ab)v = a(bv)$, and the two distributive laws $a(u+v) = au + av$ and $(a+b)v = av + bv$. Nothing else is assumed, which is why the same theory covers arrows, polynomials, matrices and functions.

## Worked: checking a candidate space

1. Take the set of polynomials of degree at most 2 with real coefficients.
2. Adding two such polynomials and multiplying by a real scalar stay within degree at most 2, so the set is closed.
3. The zero polynomial, negatives and the distributive laws are inherited from the usual algebra of polynomials, so the set is a vector space.

The set of vectors $(x,y)$ in the plane with $x \ge 0$ and $y \ge 0$ fails: it is not closed under multiplication by $-1$.

## Why the axioms matter

Every theorem later in the subject is proved from the axioms alone, so a result about $\mathbb{R}^n$ automatically holds for polynomial spaces and function spaces. When a candidate set fails one axiom, that single failure is enough to disqualify it, and the failure usually shows up as a missing zero, a missing negative, or a failed closure.

## Theorem (the space of columns is a vector space)

$\mathbb R^n$ with componentwise addition and scalar multiplication satisfies the ten vector-space axioms: associativity and commutativity of $+$, existence of $0$ and additive inverses, and the four distributive/associative scalar laws with $1v=v$.

## Proof

Each axiom is checked component by component against the field axioms of $\mathbb R$. For instance $(u+v)_i=u_i+v_i=v_i+u_i=(v+u)_i$ gives commutativity, and $(c(u+v))_i=c(u_i+v_i)=cu_i+cv_i$ gives distributivity. Because the field is commutative and associative, all ten reduce to identities in $\mathbb R$ holding for each index $i\le n$.

## Worked example

Verify closure and the distributive law for $V=\{(x,y):x,y\in\mathbb R\}$.

**Step 1.** $(x_1,y_1)+(x_2,y_2)=(x_1+x_2,y_1+y_2)$ has real entries, so $V$ is closed under $+$.

**Step 2.** $c(x,y)=(cx,cy)$ has real entries, so it is closed under scaling.

**Step 3.** $c((x_1,y_1)+(x_2,y_2))=(cx_1+cx_2,\,cy_1+cy_2)=c(x_1,y_1)+c(x_2,y_2)$.

**Answer.** Both closure conditions and the distributive law hold.

**Check.** Taking $c=2$, $(1,3)+(0,-1)=(1,2)$ and $2(1,2)=(2,4)$ equals $2(1,3)+2(0,-1)=(2,6)+(0,-2)=(2,4)$.

### Common mistake

Verifying only closure and declaring a subspace. Closure is necessary but a set of vectors can be closed and still fail, for example, to contain the zero vector.
