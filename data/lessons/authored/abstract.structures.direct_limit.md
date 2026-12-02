# Direct limits

A direct limit glues a directed system of modules into one module. It is the colimit of the diagram.

## Definition

Elements of the limit are equivalence classes of elements in the system, with two elements identified once they agree later.

## Universal property

Every compatible family of maps out of the system factors uniquely through the limit.

## Stages

A chain of n stages contributes n modules before the limit is taken.

To check your understanding, take the disjoint union, draw the cone and index the stages.

Direct limits are colimits of directed diagrams.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Direct limits and exactness)

Let $(M_i, f_{ij})$ be a directed system of $R$-modules. The direct limit $\varinjlim M_i$ is the quotient of the disjoint union by the relation $x \sim f_{ij}(x)$, and it satisfies the universal property that compatible maps to $N$ factor through it. The direct limit functor is exact.

## Proof

The relation is an equivalence because the index set is directed, so any two indices have a common upper bound where the images agree. The quotient inherits the module structure, and the canonical maps $M_i \to \varinjlim$ are compatible. For exactness, take an exact sequence of directed systems; a class in the limit represented by $x \in M_i$ maps to zero exactly when its image vanishes in some later stage, which is precisely the exactness condition at the limit, and injectivity is checked the same way.

## Worked example

Compute the direct limit of $\mathbb{Z} \xrightarrow{2}\mathbb{Z} \xrightarrow{2}\mathbb{Z} \to \cdots$.

**Step 1.** The maps are multiplication by $2$, which are injective.

**Step 2.** The limit identifies each element with its double, so $2$ becomes invertible.

**Step 3.** The resulting group is $\mathbb{Z}[1/2]$, the dyadic rationals.

**Answer.** $\varinjlim \mathbb{Z} = \mathbb{Z}[1/2]$.

**Check.** Every dyadic rational $a/2^n$ is the image of $a$ at stage $n$, and two integers become equal exactly when they agree after multiplying by a common power of $2$.

### Counterexample

Inverse limits are not exact in the same way, which is why the two constructions differ. The inverse system $\mathbb{Z} \xleftarrow{2}\mathbb{Z} \xleftarrow{2}\cdots$ has inverse limit $0$, since an element must be divisible by all powers of $2$, while each term is $\mathbb{Z}$; the derived functor $\varprojlim^1$ detects the loss. Exactness of inverse limits requires a Mittag-Leffler condition.
