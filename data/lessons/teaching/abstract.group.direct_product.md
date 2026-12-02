# Direct products of groups

## Ordered Pairs

The direct product consists of pairs with coordinatewise multiplication.

The identity is the pair of identities, and inverses are taken coordinate by coordinate.

The order of the product is the product of the factor orders.

## Element Orders

The order of a pair is the least common multiple of the coordinate orders.

The exponent of the product is the least common multiple of the factor exponents.

This is why a product of cyclic groups need not be cyclic.

## When the Product Is Cyclic

A product of two cyclic groups is cyclic exactly when the orders are coprime.

The Chinese remainder theorem is the classical number-theoretic case.

Checking coprimality is usually the fastest route to the answer.

When a product is presented as several cyclic factors, collect the orders and take the least common multiple for the exponent. If the question asks whether the product is cyclic, test pairwise coprimality rather than searching for a generator.

The same reasoning extends to any finite number of factors. Take the least common multiple of all coordinate orders for an element, and of all factor exponents for the whole product.

## Theorem (Orders and normality in a direct product)

Let $G = H \times K$. Then $|G| = |H||K|$, the subgroups $H \times \{e\}$ and $\{e\} \times K$ are normal, they intersect trivially and together generate $G$. An element $(h,k)$ has order $\operatorname{lcm}(\operatorname{ord}h, \operatorname{ord}k)$.

## Proof

The cardinality is immediate from counting pairs. Normality: $(h',k')(h,e)(h',k')^{-1} = (h'hh'^{-1}, e) \in H \times \{e\}$. Intersection is trivial by inspection, and products $(h,e)(e,k) = (h,k)$ generate. For the order, $(h,k)^m = (h^m, k^m)$ equals the identity exactly when $m$ is a multiple of both orders.

## Worked example

Identify the order and structure of $\mathbb{Z}_4 \times \mathbb{Z}_6$.

**Step 1.** The order is $24$.

**Step 2.** The element $(1,1)$ has order $\operatorname{lcm}(4,6) = 12$.

**Step 3.** The group is abelian of order $24$ but not cyclic, since no element has order $24$.

**Answer.** $\mathbb{Z}_4 \times \mathbb{Z}_6 \cong \mathbb{Z}_{12} \times \mathbb{Z}_2$.

**Check.** Both sides have order $24$ and share the invariant factor decomposition, and the largest element order on each side is $12$, confirming the isomorphism.

### Counterexample

A group with normal subgroups $H, K$ intersecting trivially and generating $G$ need not be their direct product. In $S_3$ take $H = A_3$ and $K = \{e, (12)\}$; they intersect trivially and generate $S_3$, but $K$ is not normal and the group is not $A_3 \times K$, which would be cyclic of order $6$. The isomorphism $G \cong H \times K$ needs both factors normal, and this example is the standard obstruction.
