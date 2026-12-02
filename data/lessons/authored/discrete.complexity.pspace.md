# PSPACE

PSPACE is the class of problems a Turing machine can solve using polynomially many tape cells. Quantified Boolean formulas are its standard complete problem.

## Polynomial space

The machine may run for exponential time but may not touch more than a polynomial number of cells. Reuse makes this generous.

## QBF completeness

Evaluating a quantified Boolean formula with alternating quantifiers is in PSPACE and is PSPACE-complete under polynomial reductions.

## Inclusions

\(\mathrm{NP}\subseteq\mathrm{PSPACE}\subseteq\mathrm{EXP}\). Both inclusions are believed strict, and neither strictness is known.

To check your understanding, bound the tape, read the quantifiers and place NP inside.

PSPACE captures games with polynomial board size, because a winning strategy is a quantified formula. Space, not time, is the resource that makes this class natural.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (quantified Boolean formulas are PSPACE-complete)

Let TQBF be the set of true fully quantified Boolean sentences. Then TQBF is PSPACE-complete, and evaluation by recursion uses space linear in the number of variables.

## Proof

For membership, evaluate the sentence recursively: at a $\forall$ node check both children, at an $\exists$ node check children until one is true, and at a leaf evaluate the formula. The recursion depth is the number of variables and each level stores one assignment bit, so the space is $O(n)$ beyond the formula. For hardness, a polynomial-space machine has a configuration graph of at most $2^{p(n)}$ nodes, and reachability in $p(n)$ steps is expressible as a quantified sentence built by doubling the time bound, giving a polynomial-time reduction from any PSPACE language.

## Worked example

Evaluate $\forall x\,\exists y\,[(x\vee y)\wedge(\neg x\vee\neg y)]$.

**Step 1.** At $x=0$ the formula becomes $\exists y\,[(0\vee y)\wedge(1\vee\neg y)]=\exists y\,[y]$, true with $y=1$.

**Step 2.** At $x=1$ the formula becomes $\exists y\,[(1\vee y)\wedge(0\vee\neg y)]=\exists y\,[\neg y]$, true with $y=0$.

**Step 3.** Both branches of $\forall x$ succeed.

**Answer.** The sentence is TRUE, and it expresses $x\ne y$ for some $y$ at every $x$.

**Check.** Direct evaluation of the four assignments shows the matrix is false exactly at $(0,0)$ and $(1,1)$, so each $x$ has a witness. By contrast $\forall x\,\exists y\,(x\wedge\neg y)$ is FALSE, since at $x=0$ the matrix is false for both $y$.

### Common mistake

The order of quantifiers decides the answer: $\exists y\,\forall x$ asks for one $y$ working at every $x$, which here fails at both values. A second mistake is treating QBF as a puzzle about truth tables; the point is that the alternating quantifiers model a game, which is why the problem is PSPACE-complete rather than NP-complete.
