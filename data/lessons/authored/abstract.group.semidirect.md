# Semidirect products

A semidirect product combines two groups when one acts on the other by automorphisms. It is the smallest construction that records both a normal subgroup and a compatible action.

## The product set

The underlying set is the Cartesian product of the normal subgroup N and the acting group H. The order is therefore the product of the two group orders. The first component is written additively and the second multiplicatively in the examples here.

## The action

An action is a homomorphism from H into the automorphism group of N. The action decides how the first component changes when the second component moves past it. In the inversion action on a cyclic group, h sends n to minus n.

## Multiplication

The product of (n1,h1) and (n2,h2) is (n1 plus h1 applied to n2, h1 h2). The rule is not the direct-product rule unless the action is trivial. Computing the first component is the main exercise.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

## Theorem (Recognition of semidirect products)

Let $G$ have subgroups $N \trianglelefteq G$ and $H \le G$ with $N \cap H = \{e\}$ and $NH = G$. Then every element is uniquely $nh$, and $G \cong N \rtimes_\varphi H$ where $\varphi(h)(n) = hnh^{-1}$.

## Proof

Uniqueness: if $n_1h_1 = n_2h_2$ then $n_2^{-1}n_1 = h_2h_1^{-1} \in N \cap H = \{e\}$, so $n_1 = n_2$ and $h_1 = h_2$. Existence of the product form is the hypothesis $NH = G$. In the group law, $(n_1h_1)(n_2h_2) = n_1(h_1n_2h_1^{-1})h_1h_2$, which is the multiplication rule of the semidirect product twisted by the conjugation action $\varphi$.

## Worked example

Show $S_3 \cong C_3 \rtimes C_2$.

**Step 1.** Take $N = A_3$ of order $3$, normal, and $H = \{e, (12)\}$ of order $2$.

**Step 2.** $N \cap H = \{e\}$ and $NH$ has order $6$, so $NH = S_3$.

**Step 3.** The action of the order-$2$ group on $N$ is inversion, since $(12)(123)(12)^{-1} = (132)$.

**Answer.** $S_3 \cong C_3 \rtimes C_2$ with the nontrivial action, which is $D_3$.

**Check.** The semidirect product with the nontrivial action has trivial centre, matching $S_3$, whereas the direct product $C_3 \times C_2$ is cyclic and abelian.

### Counterexample

Both factors normal forces the direct product, and dropping that condition can produce something else entirely. In $S_3$ the subgroups $N = A_3$ and $H = \{e,(12)\}$ generate the group with trivial intersection, but $G$ is not $C_3 \times C_2 \cong C_6$, because $C_6$ is abelian. The twisting action is real, and the semidirect product is genuinely different from the direct one.
