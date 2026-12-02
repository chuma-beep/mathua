# Group extensions

Group extensions studies a group extension describes how a normal subgroup and its quotient fit together. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Order of an extension

Order of an extension starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The quotient

The quotient carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The splitting condition

The splitting condition interprets the result and checks it against the definition. Compare with a second example and state what the answer means in group extensions.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Extensions and factor sets)

Let $N \trianglelefteq G$ with $G/N \cong Q$. Choosing a section $s : Q \to G$ with $s(1) = e$, every element is uniquely $n s(q)$, and the multiplication is determined by the action $\alpha_q(n) = s(q)ns(q)^{-1}$ and the factor set $f(q,r) = s(q)s(r)s(qr)^{-1} \in N$.

## Proof

Every $g \in G$ maps to some $q \in Q$, so $g s(q)^{-1} \in N$, giving the unique form. Multiplying two such elements gives $n_1 s(q_1) n_2 s(q_2) = n_1 \alpha_{q_1}(n_2) s(q_1)s(q_2)$, and $s(q_1)s(q_2) = f(q_1,q_2)s(q_1q_2)$. Associativity is exactly the cocycle condition on $f$, and changing the section changes $f$ by a coboundary, so the extension class lives in $H^2(Q, Z(N))$.

## Worked example

Describe the two extensions of $C_2$ by $C_2$.

**Step 1.** The split extension is $C_2 \times C_2$.

**Step 2.** The nonsplit one is $C_4$, where the quotient map sends a generator to the nontrivial element.

**Step 3.** The factor set for $C_4$ is nontrivial: choosing a section, $s(q)^2$ equals the generator of the kernel.

**Answer.** There are exactly two extensions, $C_2 \times C_2$ and $C_4$, distinguished by the class in $H^2(C_2, C_2) \cong C_2$.

**Check.** Both have order $4$ with a normal subgroup of order $2$ and quotient of order $2$, and they are non-isomorphic, so the classification is complete.

### Counterexample

An extension need not split, so the semidirect product is not the general case. The extension $0 \to C_2 \to C_4 \to C_2 \to 0$ has no subgroup mapping isomorphically onto the quotient: any such subgroup would give an element of order $2$ outside the kernel, but $C_4$ has a unique element of order $2$, which lies in the kernel. The factor set detects exactly this failure.
