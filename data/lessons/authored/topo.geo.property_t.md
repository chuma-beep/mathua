# Property (T)

Property (T) is a strong rigidity of unitary representations. Finite groups and higher-rank lattices have it, while free abelian groups of positive rank and free groups do not.

## Abelian groups

A free abelian group of positive rank does not have property (T). Its characters give almost invariant vectors without invariant ones.

## Finite groups

Every finite group has property (T). Averaging any vector over the group produces an invariant vector.

## Higher rank

The group \(\mathrm{SL}(3,\mathbb{Z})\) has property (T). Kazhdan's theorem covers lattices in higher-rank semisimple groups.

To check your understanding, recognise the failure, average over the group and recognise the lattice.

Property (T) is the opposite of amenability for many groups.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (property (T) is a fixed-point property and passes to quotients).** A discrete group $G$ has Kazhdan's property (T) if every unitary representation $\pi$ of $G$ that has almost invariant unit vectors, meaning for every finite $F$ and $\epsilon > 0$ there is a unit $v$ with $\|\pi(g)v - v\| < \epsilon$ for all $g \in F$, actually has a nonzero invariant vector. Equivalently, there is a pair $(F, \epsilon)$ such that any unitary representation with an $(F,\epsilon)$-invariant unit vector has an invariant vector. Property (T) passes to quotients: if $G$ has (T) and $N \triangleleft G$, then $G/N$ has (T).

## Proof

The equivalence of the two formulations is the Delorme–Guichardet theorem; the direction needed here is that the quantitative form with a fixed pair $(F,\epsilon)$ implies the qualitative one, since an almost invariant vector for the qualitative definition can be rescaled and averaged to satisfy any fixed $(F,\epsilon)$ if no invariant vector exists, contradicting the quantitative form.

Quotients: let $\pi$ be a unitary representation of $G/N$ with an $(F_{G/N}, \epsilon)$-invariant unit vector. Compose with the quotient map $q : G \to G/N$ to get a representation of $G$. Choose a finite $F \subseteq G$ mapping onto $F_{G/N}$, so $\pi(q(g))v$ is close to $v$ for all $g \in F$. By (T) for $G$, the vector $v$ is invariant under $\pi \circ q$, hence under $\pi$ on $G/N$, so $G/N$ has the same fixed-point property.

## Worked example

Show that $\mathbb{Z}^2$ does not have property (T).

**Step 1.** Let $\pi_k$ be the representation of $\mathbb{Z}^2$ on $\mathbb{C}$ given by $\pi_k(m,n) = e^{2\pi i (m + \alpha n)/k}$ with $\alpha$ irrational, a character.

**Step 2.** Every vector is an eigenvector, so $\|\pi_k(g)v - v\| = |e^{2\pi i \theta_g/k} - 1|$, where $\theta_g = m + \alpha n$.

**Step 3.** For a fixed finite $F$ choose $k$ larger than $2\pi \max_{g\in F}|\theta_g|/\epsilon$; then $|\theta_g|/k < \epsilon/(2\pi)$ and $|e^{i\theta_g/k} - 1| \le |\theta_g|/k < \epsilon$ for all $g \in F$.

**Step 4.** No unit vector is invariant, because $\pi_k(g)v = v$ would force $e^{2\pi i \theta_g/k} = 1$, which fails for $g = (1,0)$ when $k > 1$.

**Answer.** $\mathbb{Z}^2$ has almost invariant vectors with no invariant vector, so it does not have (T).

**Check.** The same computation with $G = \mathbb{Z}$ and $\pi_k(n) = e^{2\pi i n/k}$ shows $\mathbb{Z}$ fails (T), consistent with $\mathbb{Z}$ being amenable and with the fact that (T) implies non-amenability for infinite groups.

### Counterexample

Having a spectral gap is not the same as having no almost invariant vectors for a single representation; the quantifier over all representations matters. A finite group has (T) trivially, because averaging any vector over the group produces an invariant vector, and its trivial representation has a gap. In contrast, the free group $F_2$ has a spectral gap in its regular representation yet fails (T), since its action on the boundary tree gives almost invariant vectors without invariant ones; the regular representation is one representation, while (T) quantifies over every unitary representation. So "there is a gap for the representation I care about" is strictly weaker than property (T), and using the former to claim the latter is the standard error.
