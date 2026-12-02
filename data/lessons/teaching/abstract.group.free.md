# Free Groups

**Free group:** $F(S)$ on a set $S$ is the group of reduced words in $S$ with no relations beyond cancellation: every group with $|S|$ generators is a quotient of it. Free means maximally unconstrained.

## Worked: F_1 is Z

Reduce words in one generator $a$:
1. Every word collapses to $a^n$ for some integer $n$ (negative $n$ for inverses).
2. The map $a^n \mapsto n$ is a bijection respecting the operation.
3. So $F_1 \cong \mathbb Z$: rank 1 free is just the integers.

So freeness on one generator adds nothing beyond integer arithmetic.

## Worked: F_2 is non-abelian

Compare $aba^{-1}b^{-1}$ against the identity:
1. No cancellation is possible: the word is already reduced and nonempty.
2. In particular $ab \neq ba$: the generators do not commute.
3. So $F_2$ is non-abelian, two free generators already escape commutativity.

So relations are the only source of commutativity; with none imposed, even two generators stay wild.

## Abelianization

Killing all commutators collapses $F_n$ to $\mathbb Z^n$: $F_n/[F_n, F_n] \cong \mathbb Z^n$. The abelianization counts the generators and forgets everything else.

## Theorem (Universal property of free groups)

Let $F(S)$ be the set of reduced words in the alphabet $S \cup S^{-1}$, with concatenation followed by cancellation. Then $F(S)$ is a group, and for any group $G$ and any map $f : S \to G$ there is a unique homomorphism $\bar f : F(S) \to G$ extending $f$.

## Proof

Associativity follows because both $(uv)w$ and $u(vw)$ reduce to the unique reduced word obtained by cancelling all adjacent inverse pairs in the concatenation. The empty word is the identity and reversal with inversion gives inverses. For the universal property, define $\bar f$ on a reduced word $s_1^{\epsilon_1}\cdots s_n^{\epsilon_n}$ by $\prod f(s_i)^{\epsilon_i}$; this is well defined because inserting or deleting an adjacent pair $s s^{-1}$ multiplies by $f(s)f(s)^{-1} = e$, and uniqueness is forced on generators.

## Worked example

Describe $F(\{a\})$.

**Step 1.** Reduced words in $a, a^{-1}$ are the powers $a^n$.

**Step 2.** Concatenation adds exponents.

**Step 3.** So $F(\{a\}) \cong \mathbb{Z}$.

**Answer.** The free group on one generator is infinite cyclic.

**Check.** The universal property says homomorphisms $F(\{a\}) \to G$ correspond to choices of one element of $G$, which is the same as the universal property of $\mathbb{Z}$.

### Counterexample

Not every presentation defines a finite or even a nontrivial group, and the naive word problem has no easy answer. The presentation $\langle a, b \mid a^{-1}ba = b^2,\ b^{-1}ab = a^2\rangle$ forces $a = b = e$, so the group is trivial although the relations look unassuming. Deciding whether a presentation collapses is undecidable in general, which is why free groups are described by a universal property rather than by manipulating relations freely.
